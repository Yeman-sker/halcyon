package health

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DefaultSyncDir is the iCloud Shortcuts directory where iPhone Apple Health
// exports land.
func DefaultSyncDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library", "Mobile Documents", "iCloud~is~workflow~my~workflows", "Documents", "HealthSync")
}

// DaySummary holds aggregated Apple Health metrics for a single calendar day.
type DaySummary struct {
	Date           string  // YYYY-MM-DD
	Steps          int
	DistanceKm     float64
	ActiveCalories float64
	FlightsClimbed int
	SleepHours     float64 // populated when sample\tSleep rows exist
	HasSteps       bool
	HasDistance    bool
	HasActiveCal   bool
	HasFlights     bool
	HasSleep       bool
}

// Snapshot is the merged Apple Health dataset across all health-*.txt files.
type Snapshot struct {
	SyncDir     string
	LatestFile  string
	GeneratedAt time.Time
	WindowDays  int
	FileCount   int
	Days        []DaySummary // ascending by Date
	Warnings    []string
}

// Latest returns the most recent day's summary, if any.
func (s Snapshot) Latest() (DaySummary, bool) {
	if len(s.Days) == 0 {
		return DaySummary{}, false
	}
	return s.Days[len(s.Days)-1], true
}

// DayOrLatest returns the summary for date (YYYY-MM-DD), falling back to the
// latest available day when date is not present. The boolean indicates whether
// the exact requested date was found.
func (s Snapshot) DayOrLatest(date string) (DaySummary, bool, bool) {
	for i := len(s.Days) - 1; i >= 0; i-- {
		if s.Days[i].Date == date {
			return s.Days[i], true, true
		}
	}
	if len(s.Days) > 0 {
		return s.Days[len(s.Days)-1], false, true
	}
	return DaySummary{Date: date}, false, false
}

// Recent returns up to n most recent days in chronological order.
func (s Snapshot) Recent(n int) []DaySummary {
	if n <= 0 || len(s.Days) == 0 {
		return nil
	}
	if len(s.Days) <= n {
		out := make([]DaySummary, len(s.Days))
		copy(out, s.Days)
		return out
	}
	out := make([]DaySummary, n)
	copy(out, s.Days[len(s.Days)-n:])
	return out
}

// AverageActiveCalories returns the mean active calories over the given days
// that have active calorie data.
func AverageActiveCalories(days []DaySummary) float64 {
	var sum float64
	var count int
	for _, d := range days {
		if d.HasActiveCal {
			sum += d.ActiveCalories
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// AverageSteps returns the mean steps over days that have step data.
func AverageSteps(days []DaySummary) int {
	var sum int
	var count int
	for _, d := range days {
		if d.HasSteps {
			sum += d.Steps
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return int(math.Round(float64(sum) / float64(count)))
}

type parsedFile struct {
	name        string
	generatedAt time.Time
	windowDays  int
	days        map[string]*DaySummary
}

// LoadDir reads and merges all health-YYYY-MM-DD.txt files in dir. Newer files
// take precedence for overlapping dates while preserving earlier history.
func LoadDir(dir string) (Snapshot, error) {
	snap := Snapshot{SyncDir: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return snap, err
	}

	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, "health-") && strings.HasSuffix(name, ".txt") {
			paths = append(paths, filepath.Join(dir, name))
		}
	}
	if len(paths) == 0 {
		return snap, nil
	}
	sort.Strings(paths)

	var files []parsedFile
	for _, p := range paths {
		pf, err := parseFile(p)
		if err != nil {
			snap.Warnings = append(snap.Warnings, fmt.Sprintf("%s: %v", filepath.Base(p), err))
			continue
		}
		files = append(files, pf)
	}
	if len(files) == 0 {
		return snap, nil
	}

	// Sort by generated timestamp when available, breaking ties by filename.
	sort.SliceStable(files, func(i, j int) bool {
		if !files[i].generatedAt.IsZero() && !files[j].generatedAt.IsZero() && !files[i].generatedAt.Equal(files[j].generatedAt) {
			return files[i].generatedAt.Before(files[j].generatedAt)
		}
		return files[i].name < files[j].name
	})

	merged := make(map[string]*DaySummary)
	for _, pf := range files {
		for date, d := range pf.days {
			dst, ok := merged[date]
			if !ok {
				cp := *d
				merged[date] = &cp
				continue
			}
			if d.HasSteps {
				dst.Steps = d.Steps
				dst.HasSteps = true
			}
			if d.HasDistance {
				dst.DistanceKm = d.DistanceKm
				dst.HasDistance = true
			}
			if d.HasActiveCal {
				dst.ActiveCalories = d.ActiveCalories
				dst.HasActiveCal = true
			}
			if d.HasFlights {
				dst.FlightsClimbed = d.FlightsClimbed
				dst.HasFlights = true
			}
			if d.HasSleep {
				dst.SleepHours = d.SleepHours
				dst.HasSleep = true
			}
		}
	}

	latest := files[len(files)-1]
	snap.LatestFile = latest.name
	snap.GeneratedAt = latest.generatedAt
	snap.WindowDays = latest.windowDays
	snap.FileCount = len(files)

	dates := make([]string, 0, len(merged))
	for date := range merged {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	snap.Days = make([]DaySummary, 0, len(dates))
	for _, date := range dates {
		snap.Days = append(snap.Days, *merged[date])
	}
	return snap, nil
}

func parseFile(path string) (parsedFile, error) {
	f, err := os.Open(path)
	if err != nil {
		return parsedFile{}, err
	}
	defer f.Close()

	pf := parsedFile{
		name: filepath.Base(path),
		days: make(map[string]*DaySummary),
	}

	type sleepAccum struct {
		asleepHours float64
		inBedHours  float64
	}
	sleepByDate := make(map[string]*sleepAccum)

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		switch fields[0] {
		case "generated":
			if len(fields) >= 2 {
				if ts, ok := parseTimestamp(fields[1]); ok {
					pf.generatedAt = ts
				}
			}
		case "window_days":
			if len(fields) >= 2 {
				if n, err := strconv.Atoi(strings.TrimSpace(fields[1])); err == nil {
					pf.windowDays = n
				}
			}
		case "day":
			if len(fields) < 6 {
				continue
			}
			metric := strings.TrimSpace(fields[1])
			date := extractDate(fields[2])
			if date == "" {
				continue
			}
			val, err := strconv.ParseFloat(strings.TrimSpace(fields[4]), 64)
			if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
				continue
			}
			unit := strings.ToLower(strings.TrimSpace(fields[5]))
			day := getOrCreateDay(pf.days, date)
			switch metric {
			case "Steps":
				day.Steps = int(math.Round(val))
				day.HasSteps = true
			case "Walking + Running Distance":
				day.DistanceKm = normalizeDistanceKm(val, unit)
				day.HasDistance = true
			case "Active Calories", "Active Energy":
				day.ActiveCalories = normalizeCaloriesKcal(val, unit)
				day.HasActiveCal = true
			case "Flights Climbed":
				day.FlightsClimbed = int(math.Round(val))
				day.HasFlights = true
			case "Sleep":
				day.SleepHours = normalizeSleepHours(val, unit)
				day.HasSleep = true
			}
		case "sample":
			if len(fields) < 5 {
				continue
			}
			metric := strings.TrimSpace(fields[1])
			if !strings.EqualFold(metric, "Sleep") && !strings.Contains(strings.ToLower(metric), "sleep") {
				continue
			}
			startTS, okStart := parseTimestamp(fields[2])
			endTS, okEnd := parseTimestamp(fields[3])
			date := extractDate(fields[3])
			if date == "" {
				date = extractDate(fields[2])
			}
			if date == "" {
				continue
			}
			rawVal := strings.TrimSpace(fields[4])
			unit := ""
			if len(fields) >= 6 {
				unit = strings.ToLower(strings.TrimSpace(fields[5]))
			}
			acc := sleepByDate[date]
			if acc == nil {
				acc = &sleepAccum{}
				sleepByDate[date] = acc
			}
			if num, err := strconv.ParseFloat(rawVal, 64); err == nil && !math.IsNaN(num) && num > 0 {
				acc.asleepHours += normalizeSleepHours(num, unit)
				continue
			}
			if okStart && okEnd && endTS.After(startTS) {
				durHours := endTS.Sub(startTS).Hours()
				stage := strings.ToLower(rawVal)
				switch {
				case strings.Contains(stage, "awake"):
					// exclude awake intervals
				case strings.Contains(stage, "inbed") || strings.Contains(stage, "in bed"):
					acc.inBedHours += durHours
				default:
					// Asleep / Core / Deep / REM / unspecified sleep sample
					acc.asleepHours += durHours
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return parsedFile{}, err
	}

	for date, acc := range sleepByDate {
		hours := acc.asleepHours
		if hours <= 0 {
			hours = acc.inBedHours
		}
		if hours > 0 {
			day := getOrCreateDay(pf.days, date)
			day.SleepHours = math.Round(hours*10) / 10
			day.HasSleep = true
		}
	}

	return pf, nil
}

func getOrCreateDay(m map[string]*DaySummary, date string) *DaySummary {
	if d, ok := m[date]; ok {
		return d
	}
	d := &DaySummary{Date: date}
	m[date] = d
	return d
}

func extractDate(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 10 && s[4] == '-' && s[7] == '-' {
		return s[:10]
	}
	if ts, ok := parseTimestamp(s); ok {
		return ts.Format("2006-01-02")
	}
	return ""
}

func parseTimestamp(raw string) (time.Time, bool) {
	s := strings.TrimSpace(raw)
	layouts := []string{
		"2006-01-02 15:04:05 -0700",
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if ts, err := time.Parse(layout, s); err == nil {
			return ts, true
		}
	}
	return time.Time{}, false
}

func normalizeDistanceKm(val float64, unit string) float64 {
	switch unit {
	case "m", "meter", "meters":
		return val / 1000.0
	case "mi", "mile", "miles":
		return val * 1.60934
	default:
		return val
	}
}

func normalizeCaloriesKcal(val float64, unit string) float64 {
	switch unit {
	case "kj":
		return val / 4.184
	default:
		return val
	}
}

func normalizeSleepHours(val float64, unit string) float64 {
	switch unit {
	case "min", "mins", "minute", "minutes":
		return val / 60.0
	case "s", "sec", "secs", "second", "seconds":
		return val / 3600.0
	default:
		return val
	}
}

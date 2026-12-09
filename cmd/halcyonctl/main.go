package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"halcyon/internal/health"
	"halcyon/internal/journal"
	"halcyon/internal/poster"
)

type globalOpts struct {
	dateStr     string
	asJSON      bool
	journalPath string
	syncDir     string
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, time.Now))
}

func run(args []string, stdout, stderr io.Writer, nowFn func() time.Time) int {
	opts, rest, err := extractGlobalFlags(args)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	now := nowFn()
	if opts.dateStr == "" {
		opts.dateStr = now.Format("2006-01-02")
	}
	targetDate, err := time.ParseInLocation("2006-01-02", opts.dateStr, now.Location())
	if err != nil {
		fmt.Fprintf(stderr, "invalid --date %q (expected YYYY-MM-DD)\n", opts.dateStr)
		return 2
	}
	if opts.journalPath == "" {
		opts.journalPath = journal.DefaultJournalPath()
	}
	if opts.syncDir == "" {
		opts.syncDir = health.DefaultSyncDir()
	}

	if len(rest) == 0 || rest[0] == "-h" || rest[0] == "--help" || rest[0] == "help" {
		printUsage(stdout)
		return 0
	}

	var cmdErr error
	switch rest[0] {
	case "status":
		cmdErr = cmdStatus(opts, targetDate, stdout)
	case "meal":
		cmdErr = cmdMeal(opts, targetDate, rest[1:], now, stdout)
	case "water":
		cmdErr = cmdWater(opts, rest[1:], stdout)
	case "workout":
		cmdErr = cmdWorkout(opts, rest[1:], stdout)
	case "body":
		cmdErr = cmdBody(opts, rest[1:], stdout)
	case "checkin":
		cmdErr = cmdCheckin(opts, rest[1:], stdout)
	case "coach":
		cmdErr = cmdCoach(opts, rest[1:], now, stdout)
	case "mealplan":
		cmdErr = cmdMealPlan(opts, rest[1:], now, stdout)
	case "poster":
		cmdErr = cmdPoster(opts, targetDate, rest[1:], stdout)
	default:
		cmdErr = fmt.Errorf("unknown command %q (run `halcyonctl help`)", rest[0])
	}

	if cmdErr != nil {
		if opts.asJSON {
			_ = writeJSON(stderr, map[string]any{"ok": false, "error": cmdErr.Error()})
		} else {
			fmt.Fprintf(stderr, "error: %v\n", cmdErr)
		}
		return 1
	}
	return 0
}

// extractGlobalFlags strips global flags (--date, --json, --journal, --sync-dir)
// regardless of whether they appear before or after the subcommand.
func extractGlobalFlags(args []string) (globalOpts, []string, error) {
	var opts globalOpts
	var rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--json":
			opts.asJSON = true
		case strings.HasPrefix(a, "--json="):
			v, err := strconv.ParseBool(strings.TrimPrefix(a, "--json="))
			if err != nil {
				return opts, nil, fmt.Errorf("invalid --json value: %w", err)
			}
			opts.asJSON = v
		case a == "--date":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("--date requires YYYY-MM-DD")
			}
			i++
			opts.dateStr = strings.TrimSpace(args[i])
		case strings.HasPrefix(a, "--date="):
			opts.dateStr = strings.TrimSpace(strings.TrimPrefix(a, "--date="))
		case a == "--journal":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("--journal requires a file path")
			}
			i++
			opts.journalPath = strings.TrimSpace(args[i])
		case strings.HasPrefix(a, "--journal="):
			opts.journalPath = strings.TrimSpace(strings.TrimPrefix(a, "--journal="))
		case a == "--sync-dir":
			if i+1 >= len(args) {
				return opts, nil, fmt.Errorf("--sync-dir requires a directory path")
			}
			i++
			opts.syncDir = strings.TrimSpace(args[i])
		case strings.HasPrefix(a, "--sync-dir="):
			opts.syncDir = strings.TrimSpace(strings.TrimPrefix(a, "--sync-dir="))
		default:
			rest = append(rest, a)
		}
	}
	return opts, rest, nil
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `halcyonctl — Halcyon × Cindy 命令行控制桥

全局标志（可置于子命令前或后）：
  --date YYYY-MM-DD    目标日期（默认今日）
  --json               输出结构化 JSON（供 Agent 解析）
  --journal <path>     指定 halcyon-journal.json 路径
  --sync-dir <path>    指定 Apple Health HealthSync 目录

子命令：
  status
      融合 Apple Health + Journal 输出当日完整状态、营养余量、红线、餐食照片与备菜预告
  meal add --slot 早餐|午餐|晚餐|加餐|饮品 --name "..." --cal N --protein N [--time HH:MM] [--photo <path>...] [--note "..."]
  meal photo --id <meal-id> --add <path> [--add <path2>...] [--note "..."]
  meal remove --id <id>
  meal list
  mealplan set [--meal "时段|菜名|简短说明"...] [--grocery "食材名|备注"...] [--bought "食材名|备注"...] [--headline "..."] [--footnote "..."] [--json-input '<json>']
  mealplan show
  mealplan clear
  water add <ml>
  water set <ml>
  workout set [--cardio=bool] [--stretch=bool] [--squats=bool] [--pushups=bool] [--plank=bool]
  body set [--leg normal|mild_soreness|sharp_pain] [--sleep <hours>] [--hypoglycemia=bool] [--notes "..."]
  checkin add --weight <kg> [--waist <cm>] [--note "..."]
  coach set [--workout "..."] [--detail "..."] [--note "..."] [--mode normal|exam_care|recovery]
  coach clear
  poster [--hide-weight=true|false] [--out <path>]
`)
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func weekdayCN(w time.Weekday) string {
	names := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	return names[int(w)%7]
}

// --- 1. status ---

type statusPayload struct {
	Date      string                `json:"date"`
	Weekday   string                `json:"weekday"`
	Health    statusHealth          `json:"health"`
	Nutrition statusNutrition       `json:"nutrition"`
	Water     statusWater           `json:"water"`
	Workout   statusWorkout         `json:"workout"`
	Body      statusBody            `json:"body"`
	Safety    statusSafety          `json:"safety"`
	Sprint    statusSprint          `json:"sprint"`
	MealPlan  *journal.MealPlanHint `json:"mealPlan,omitempty"`
}

type statusHealth struct {
	Synced         bool    `json:"synced"`
	ExactDate      bool    `json:"exactDate"`
	HealthDate     string  `json:"healthDate,omitempty"`
	GeneratedAt    string  `json:"generatedAt,omitempty"`
	Steps          int     `json:"steps"`
	ActiveCalories float64 `json:"activeCalories"`
	DistanceKm     float64 `json:"distanceKm"`
	FlightsClimbed int     `json:"flightsClimbed"`
	SleepHours     float64 `json:"sleepHours"`
	AvgSteps7d     int     `json:"avgSteps7d"`
	PeakSteps7d    int     `json:"peakSteps7d"`
}

type statusNutrition struct {
	Calories          int                 `json:"calories"`
	CalorieFloor      int                 `json:"calorieFloor"`
	CalorieTargetMin  int                 `json:"calorieTargetMin"`
	CalorieTargetMax  int                 `json:"calorieTargetMax"`
	RemainingCalories int                 `json:"remainingCalories"`
	ProteinG          int                 `json:"proteinG"`
	ProteinTargetMin  int                 `json:"proteinTargetMin"`
	ProteinTargetMax  int                 `json:"proteinTargetMax"`
	RemainingProteinG int                 `json:"remainingProteinG"`
	Meals             []journal.MealEntry `json:"meals"`
}

type statusWater struct {
	WaterMl          int `json:"waterMl"`
	WaterMinMl       int `json:"waterMinMl"`
	WaterMaxMl       int `json:"waterMaxMl"`
	RemainingWaterMl int `json:"remainingWaterMl"`
}

type statusStrength struct {
	Squats         bool `json:"squats"`
	Pushups        bool `json:"pushups"`
	Plank          bool `json:"plank"`
	CompletedCount int  `json:"completedCount"`
	AllDone        bool `json:"allDone"`
}

type statusWorkout struct {
	CardioDone      bool           `json:"cardioDone"`
	StretchDone     bool           `json:"stretchDone"`
	Strength        statusStrength `json:"strength"`
	EffectiveTitle  string         `json:"effectiveTitle"`
	EffectiveDetail string         `json:"effectiveDetail"`
	Duration        string         `json:"duration"`
	CoachOverride   bool           `json:"coachOverride"`
	CoachBadge      string         `json:"coachBadge,omitempty"`
	CoachMode       string         `json:"coachMode"`
	CoachNote       string         `json:"coachNote,omitempty"`
}

type statusBody struct {
	SleepHours     float64           `json:"sleepHours"`
	MinSleepHours  float64           `json:"minSleepHours"`
	LegStatus      journal.LegStatus `json:"legStatus"`
	LegStatusLabel string            `json:"legStatusLabel"`
	Hypoglycemia   bool              `json:"hypoglycemia"`
	Notes          string            `json:"notes,omitempty"`
}

type statusSafety struct {
	Triggered bool     `json:"triggered"`
	Reasons   []string `json:"reasons,omitempty"`
	Action    string   `json:"action,omitempty"`
}

type statusSprint struct {
	DayIndex          int     `json:"dayIndex"`
	DurationDays      int     `json:"durationDays"`
	RemainingDays     int     `json:"remainingDays"`
	EndDate           string  `json:"endDate"`
	InitialWeightKg   float64 `json:"initialWeightKg"`
	CurrentWeightKg   float64 `json:"currentWeightKg"`
	LostKg            float64 `json:"lostKg"`
	TargetMinKg       float64 `json:"targetMinKg"`
	TargetMaxKg       float64 `json:"targetMaxKg"`
	Phase             int     `json:"phase"`
	PhaseName         string  `json:"phaseName"`
	Phase2ThresholdKg float64 `json:"phase2ThresholdKg"`
	ToPhase2Kg        float64 `json:"toPhase2Kg"`
	BMI               float64 `json:"bmi"`
	LatestWaistCm     float64 `json:"latestWaistCm,omitempty"`
}

func cmdStatus(opts globalOpts, targetDate time.Time, stdout io.Writer) error {
	st, err := journal.Load(opts.journalPath)
	if err != nil {
		return err
	}
	day := *st.Day(opts.dateStr)
	plan := st.Plan

	snap, _ := health.LoadDir(opts.syncDir)
	hDay, exact, hasHealth := snap.DayOrLatest(opts.dateStr)
	recent7 := snap.Recent(7)
	avg7 := health.AverageSteps(recent7)
	peak7 := 0
	for _, r := range recent7 {
		if r.Steps > peak7 {
			peak7 = r.Steps
		}
	}

	sleepHours := day.SleepHours
	if sleepHours == 0 && exact && hDay.HasSleep && hDay.SleepHours > 0 {
		sleepHours = hDay.SleepHours
	}
	evalDay := day
	evalDay.SleepHours = sleepHours
	alert := journal.EvaluateSafety(evalDay, plan)
	sprint := journal.ComputeSprint(targetDate, plan, st.WeeklyCheckins, day.LegStatus)
	eff := journal.EffectiveSchedule(targetDate.Weekday(), sprint.Phase, day)

	cals := day.TotalCalories()
	pro := day.TotalProtein()
	proGoal := 120
	if plan.ProteinMinG > 0 && plan.ProteinMaxG > 0 {
		proGoal = (plan.ProteinMinG + plan.ProteinMaxG) / 2
	}
	remPro := proGoal - pro
	if remPro < 0 {
		remPro = 0
	}
	remWater := plan.WaterMaxMl - day.WaterMl
	if remWater < 0 {
		remWater = 0
	}
	p2Thresh := plan.Phase2ThresholdKg()
	toP2 := math.Round((sprint.CurrentWeight-p2Thresh)*10) / 10
	if toP2 < 0 {
		toP2 = 0
	}
	meals := day.Meals
	if meals == nil {
		meals = []journal.MealEntry{}
	}

	genAt := ""
	if !snap.GeneratedAt.IsZero() {
		genAt = snap.GeneratedAt.Format(time.RFC3339)
	}

	payload := statusPayload{
		Date:    opts.dateStr,
		Weekday: weekdayCN(targetDate.Weekday()),
		Health: statusHealth{
			Synced:         hasHealth,
			ExactDate:      exact,
			HealthDate:     hDay.Date,
			GeneratedAt:    genAt,
			Steps:          hDay.Steps,
			ActiveCalories: math.Round(hDay.ActiveCalories*10) / 10,
			DistanceKm:     math.Round(hDay.DistanceKm*100) / 100,
			FlightsClimbed: hDay.FlightsClimbed,
			SleepHours:     hDay.SleepHours,
			AvgSteps7d:     avg7,
			PeakSteps7d:    peak7,
		},
		Nutrition: statusNutrition{
			Calories:          cals,
			CalorieFloor:      plan.CalorieFloor,
			CalorieTargetMin:  plan.CalorieTargetMin,
			CalorieTargetMax:  plan.CalorieTargetMax,
			RemainingCalories: plan.CalorieTargetMax - cals,
			ProteinG:          pro,
			ProteinTargetMin:  plan.ProteinMinG,
			ProteinTargetMax:  plan.ProteinMaxG,
			RemainingProteinG: remPro,
			Meals:             meals,
		},
		Water: statusWater{
			WaterMl:          day.WaterMl,
			WaterMinMl:       plan.WaterMinMl,
			WaterMaxMl:       plan.WaterMaxMl,
			RemainingWaterMl: remWater,
		},
		Workout: statusWorkout{
			CardioDone:  day.CardioDone,
			StretchDone: day.StretchDone,
			Strength: statusStrength{
				Squats:         day.Strength.Squats,
				Pushups:        day.Strength.Pushups,
				Plank:          day.Strength.Plank,
				CompletedCount: day.Strength.CompletedCount(),
				AllDone:        day.Strength.AllDone(),
			},
			EffectiveTitle:  eff.Title,
			EffectiveDetail: eff.Detail,
			Duration:        eff.Duration,
			CoachOverride:   eff.CoachOverride,
			CoachBadge:      eff.Badge,
			CoachMode:       eff.Mode,
			CoachNote:       eff.Note,
		},
		Body: statusBody{
			SleepHours:     sleepHours,
			MinSleepHours:  plan.MinSleepHours,
			LegStatus:      day.LegStatus,
			LegStatusLabel: day.LegStatus.Label(),
			Hypoglycemia:   day.Hypoglycemia,
			Notes:          day.Notes,
		},
		Safety: statusSafety{
			Triggered: alert.Triggered,
			Reasons:   alert.Reasons,
			Action:    alert.Action,
		},
		Sprint: statusSprint{
			DayIndex:          sprint.DayIndex,
			DurationDays:      plan.DurationDays,
			RemainingDays:     sprint.RemainingDays,
			EndDate:           sprint.EndDate,
			InitialWeightKg:   plan.InitialWeightKg,
			CurrentWeightKg:   sprint.CurrentWeight,
			LostKg:            math.Round(sprint.LostKg*10) / 10,
			TargetMinKg:       plan.TargetMinKg,
			TargetMaxKg:       plan.TargetMaxKg,
			Phase:             sprint.Phase,
			PhaseName:         sprint.PhaseName,
			Phase2ThresholdKg: p2Thresh,
			ToPhase2Kg:        toP2,
			BMI:               math.Round(sprint.BMI*10) / 10,
			LatestWaistCm:     sprint.LatestWaistCm,
		},
		MealPlan: st.MealPlan,
	}

	if opts.asJSON {
		return writeJSON(stdout, payload)
	}

	fmt.Fprintf(stdout, "Halcyon · %s (%s) · DAY %02d / %d\n", payload.Date, payload.Weekday, payload.Sprint.DayIndex, payload.Sprint.DurationDays)
	if payload.Health.Synced {
		tag := ""
		if !payload.Health.ExactDate {
			tag = fmt.Sprintf(" [最近数据 %s]", payload.Health.HealthDate)
		}
		fmt.Fprintf(stdout, "运动%s: %d 步 · %.0f kcal · %.2f km · %d 层（7日均 %d 步）\n",
			tag, payload.Health.Steps, payload.Health.ActiveCalories, payload.Health.DistanceKm, payload.Health.FlightsClimbed, payload.Health.AvgSteps7d)
	} else {
		fmt.Fprintln(stdout, "运动: 未同步 Apple 健康数据")
	}
	fmt.Fprintf(stdout, "饮食: %d / %d kcal（余 %d） · 蛋白 %d / %d g（余 %d g） · 已记 %d 餐\n",
		payload.Nutrition.Calories, payload.Nutrition.CalorieTargetMax, payload.Nutrition.RemainingCalories,
		payload.Nutrition.ProteinG, proGoal, payload.Nutrition.RemainingProteinG, len(payload.Nutrition.Meals))
	fmt.Fprintf(stdout, "饮水: %d / %d ml\n", payload.Water.WaterMl, payload.Water.WaterMaxMl)
	coachTag := ""
	if payload.Workout.CoachBadge != "" {
		coachTag = fmt.Sprintf(" [%s]", payload.Workout.CoachBadge)
	}
	fmt.Fprintf(stdout, "课表%s: %s（%s） · 有氧:%v 拉伸:%v 保肌:%d/3\n",
		coachTag, payload.Workout.EffectiveTitle, payload.Workout.EffectiveDetail,
		payload.Workout.CardioDone, payload.Workout.StretchDone, payload.Workout.Strength.CompletedCount)
	if payload.Workout.CoachNote != "" {
		fmt.Fprintf(stdout, "Cindy 叮嘱: %s\n", payload.Workout.CoachNote)
	}
	sleepStr := "未记录"
	if payload.Body.SleepHours > 0 {
		sleepStr = fmt.Sprintf("%.1fh", payload.Body.SleepHours)
	}
	fmt.Fprintf(stdout, "身体: 睡眠 %s · 小腿 %s · 低血糖:%v", sleepStr, payload.Body.LegStatusLabel, payload.Body.Hypoglycemia)
	if payload.Safety.Triggered {
		fmt.Fprintf(stdout, " · [红线预警: %s]\n", strings.Join(payload.Safety.Reasons, "; "))
	} else {
		fmt.Fprintln(stdout, " · 状态平稳")
	}
	fmt.Fprintf(stdout, "冲刺: %.1f kg -> %.0f–%.0f kg（BMI %.1f · 距 %.0f kg 二阶段差 %.1f kg · 剩 %d 天）\n",
		payload.Sprint.CurrentWeightKg, payload.Sprint.TargetMinKg, payload.Sprint.TargetMaxKg,
		payload.Sprint.BMI, payload.Sprint.Phase2ThresholdKg, payload.Sprint.ToPhase2Kg, payload.Sprint.RemainingDays)
	if payload.MealPlan != nil && !payload.MealPlan.IsEmpty() {
		fmt.Fprintf(stdout, "预告: %d 顿待吃 · %d 项备菜\n", len(payload.MealPlan.Meals), len(payload.MealPlan.Groceries))
	}
	return nil
}

// stringSliceFlag collects repeatable CLI string flags (e.g. --photo, --meal).
type stringSliceFlag []string

func (s *stringSliceFlag) String() string { return strings.Join(*s, ",") }
func (s *stringSliceFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// --- 2. meal ---

func cmdMeal(opts globalOpts, _ time.Time, args []string, now time.Time, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: halcyonctl meal <add|photo|remove|list> [flags]")
	}
	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("meal add", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		slot := fs.String("slot", "", "餐次：早餐|午餐|晚餐|加餐|饮品")
		name := fs.String("name", "", "餐食名称")
		cal := fs.Int("cal", 0, "热量 (kcal)")
		pro := fs.Int("protein", 0, "蛋白质 (g)")
		loggedAt := fs.String("time", now.Format("15:04"), "记录时间 HH:MM")
		note := fs.String("note", "", "餐食简短备注/Cindy评价")
		var photos stringSliceFlag
		fs.Var(&photos, "photo", "实拍照片路径（可重复）")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		validSlots := map[string]bool{"早餐": true, "午餐": true, "晚餐": true, "加餐": true, "饮品": true}
		if !validSlots[strings.TrimSpace(*slot)] {
			return fmt.Errorf("invalid --slot %q (expected 早餐|午餐|晚餐|加餐|饮品)", *slot)
		}
		if strings.TrimSpace(*name) == "" {
			return fmt.Errorf("--name is required")
		}
		if *cal <= 0 || *cal > 4000 {
			return fmt.Errorf("--cal must be in 1..4000")
		}
		if *pro < 0 || *pro > 300 {
			return fmt.Errorf("--protein must be in 0..300")
		}

		var added journal.MealEntry
		st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			d := s.Day(opts.dateStr)
			m := d.AddMeal(*slot, *name, *cal, *pro, *loggedAt)
			target := d.FindMeal(m.ID)
			target.Note = strings.TrimSpace(*note)
			for i, src := range photos {
				rel, err := journal.ArchiveMealPhoto(opts.journalPath, opts.dateStr, m.ID, i+1, strings.TrimSpace(src))
				if err != nil {
					return err
				}
				target.Photos = append(target.Photos, rel)
			}
			added = *target
			return nil
		})
		if err != nil {
			return err
		}
		d := st.Day(opts.dateStr)
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":            true,
				"date":          opts.dateStr,
				"added":         added,
				"totalCalories": d.TotalCalories(),
				"totalProteinG": d.TotalProtein(),
				"mealCount":     len(d.Meals),
			})
		}
		photoTag := ""
		if len(added.Photos) > 0 {
			photoTag = fmt.Sprintf(" · %d 张实拍", len(added.Photos))
		}
		fmt.Fprintf(stdout, "已记录 [%s] %s (%d kcal · %dg 蛋白%s, id=%s) — 今日累计 %d kcal / %dg\n",
			added.Slot, added.Name, added.Calories, added.ProteinG, photoTag, added.ID, d.TotalCalories(), d.TotalProtein())
		return nil

	case "photo":
		fs := flag.NewFlagSet("meal photo", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		id := fs.String("id", "", "meal id")
		note := fs.String("note", "", "更新备注")
		var adds stringSliceFlag
		fs.Var(&adds, "add", "追加实拍照片路径（可重复）")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		set := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
		if strings.TrimSpace(*id) == "" {
			return fmt.Errorf("--id is required")
		}
		if len(adds) == 0 && !set["note"] {
			return fmt.Errorf("at least one --add <path> or --note is required")
		}

		var updated journal.MealEntry
		_, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			m := s.Day(opts.dateStr).FindMeal(strings.TrimSpace(*id))
			if m == nil {
				return fmt.Errorf("meal id %q not found on %s", *id, opts.dateStr)
			}
			baseIdx := len(m.Photos)
			for i, src := range adds {
				rel, err := journal.ArchiveMealPhoto(opts.journalPath, opts.dateStr, m.ID, baseIdx+i+1, strings.TrimSpace(src))
				if err != nil {
					return err
				}
				m.Photos = append(m.Photos, rel)
			}
			if set["note"] {
				m.Note = strings.TrimSpace(*note)
			}
			updated = *m
			return nil
		})
		if err != nil {
			return err
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":   true,
				"date": opts.dateStr,
				"meal": updated,
			})
		}
		fmt.Fprintf(stdout, "已更新 [%s] %s（现含 %d 张实拍照片）\n", updated.Slot, updated.Name, len(updated.Photos))
		return nil

	case "remove":
		fs := flag.NewFlagSet("meal remove", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		id := fs.String("id", "", "meal id")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if strings.TrimSpace(*id) == "" {
			return fmt.Errorf("--id is required")
		}
		removed := false
		st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			removed = s.Day(opts.dateStr).RemoveMeal(strings.TrimSpace(*id))
			if !removed {
				return fmt.Errorf("meal id %q not found on %s", *id, opts.dateStr)
			}
			return nil
		})
		if err != nil {
			return err
		}
		d := st.Day(opts.dateStr)
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":            true,
				"date":          opts.dateStr,
				"removedId":     strings.TrimSpace(*id),
				"totalCalories": d.TotalCalories(),
				"totalProteinG": d.TotalProtein(),
				"mealCount":     len(d.Meals),
			})
		}
		fmt.Fprintf(stdout, "已删除 %s — 今日剩余 %d 餐 (%d kcal · %dg)\n", *id, len(d.Meals), d.TotalCalories(), d.TotalProtein())
		return nil

	case "list":
		st, err := journal.Load(opts.journalPath)
		if err != nil {
			return err
		}
		d := st.Day(opts.dateStr)
		meals := d.Meals
		if meals == nil {
			meals = []journal.MealEntry{}
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"date":          opts.dateStr,
				"totalCalories": d.TotalCalories(),
				"totalProteinG": d.TotalProtein(),
				"meals":         meals,
			})
		}
		if len(meals) == 0 {
			fmt.Fprintf(stdout, "%s 暂无餐食记录\n", opts.dateStr)
			return nil
		}
		for _, m := range meals {
			extra := ""
			if len(m.Photos) > 0 {
				extra = fmt.Sprintf(" · %d图", len(m.Photos))
			}
			fmt.Fprintf(stdout, "- [%s] %s  %d kcal · %dg%s  (%s, id=%s)\n", m.Slot, m.Name, m.Calories, m.ProteinG, extra, m.LoggedAt, m.ID)
		}
		fmt.Fprintf(stdout, "合计: %d kcal · %dg 蛋白\n", d.TotalCalories(), d.TotalProtein())
		return nil

	default:
		return fmt.Errorf("unknown meal subcommand %q (expected add|photo|remove|list)", args[0])
	}
}

// --- 3. water ---

func cmdWater(opts globalOpts, args []string, stdout io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: halcyonctl water <add|set> <ml>")
	}
	sub := args[0]
	ml, err := strconv.Atoi(strings.TrimSpace(args[1]))
	if err != nil {
		return fmt.Errorf("invalid ml value %q: %w", args[1], err)
	}
	if sub != "add" && sub != "set" {
		return fmt.Errorf("unknown water subcommand %q (expected add|set)", sub)
	}
	if sub == "set" && (ml < 0 || ml > 6000) {
		return fmt.Errorf("water set value must be in 0..6000")
	}

	st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
		d := s.Day(opts.dateStr)
		if sub == "add" {
			d.WaterMl += ml
		} else {
			d.WaterMl = ml
		}
		if d.WaterMl < 0 {
			d.WaterMl = 0
		}
		if d.WaterMl > 6000 {
			d.WaterMl = 6000
		}
		return nil
	})
	if err != nil {
		return err
	}
	cur := st.Day(opts.dateStr).WaterMl
	if opts.asJSON {
		return writeJSON(stdout, map[string]any{
			"ok":         true,
			"date":       opts.dateStr,
			"waterMl":    cur,
			"waterMaxMl": st.Plan.WaterMaxMl,
		})
	}
	fmt.Fprintf(stdout, "%s 饮水更新为 %d / %d ml\n", opts.dateStr, cur, st.Plan.WaterMaxMl)
	return nil
}

// --- 4. workout ---

func cmdWorkout(opts globalOpts, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "set" {
		return fmt.Errorf("usage: halcyonctl workout set [--cardio=bool] [--stretch=bool] [--squats=bool] [--pushups=bool] [--plank=bool]")
	}
	fs := flag.NewFlagSet("workout set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cardio := fs.Bool("cardio", false, "")
	stretch := fs.Bool("stretch", false, "")
	squats := fs.Bool("squats", false, "")
	pushups := fs.Bool("pushups", false, "")
	plank := fs.Bool("plank", false, "")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if len(set) == 0 {
		return fmt.Errorf("at least one workout flag must be provided")
	}

	st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
		d := s.Day(opts.dateStr)
		if set["cardio"] {
			d.CardioDone = *cardio
		}
		if set["stretch"] {
			d.StretchDone = *stretch
		}
		if set["squats"] {
			d.Strength.Squats = *squats
		}
		if set["pushups"] {
			d.Strength.Pushups = *pushups
		}
		if set["plank"] {
			d.Strength.Plank = *plank
		}
		return nil
	})
	if err != nil {
		return err
	}
	d := st.Day(opts.dateStr)
	if opts.asJSON {
		return writeJSON(stdout, map[string]any{
			"ok":          true,
			"date":        opts.dateStr,
			"cardioDone":  d.CardioDone,
			"stretchDone": d.StretchDone,
			"strength":    d.Strength,
		})
	}
	fmt.Fprintf(stdout, "%s 训练打卡已更新: 有氧=%v 拉伸=%v 保肌=%d/3\n",
		opts.dateStr, d.CardioDone, d.StretchDone, d.Strength.CompletedCount())
	return nil
}

// --- 5. body ---

func cmdBody(opts globalOpts, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "set" {
		return fmt.Errorf("usage: halcyonctl body set [--leg normal|mild_soreness|sharp_pain] [--sleep <hours>] [--hypoglycemia=bool] [--notes \"...\"]")
	}
	fs := flag.NewFlagSet("body set", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	leg := fs.String("leg", "", "")
	sleep := fs.Float64("sleep", 0, "")
	hypo := fs.Bool("hypoglycemia", false, "")
	notes := fs.String("notes", "", "")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	if len(set) == 0 {
		return fmt.Errorf("at least one body flag must be provided")
	}
	if set["leg"] {
		switch journal.LegStatus(*leg) {
		case journal.LegNormal, journal.LegMildSoreness, journal.LegSharpPain:
		default:
			return fmt.Errorf("invalid --leg %q (expected normal|mild_soreness|sharp_pain)", *leg)
		}
	}
	if set["sleep"] && (*sleep < 0 || *sleep > 24) {
		return fmt.Errorf("--sleep must be in 0..24")
	}

	st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
		d := s.Day(opts.dateStr)
		if set["leg"] {
			d.LegStatus = journal.LegStatus(*leg)
		}
		if set["sleep"] {
			d.SleepHours = math.Round(*sleep*10) / 10
		}
		if set["hypoglycemia"] {
			d.Hypoglycemia = *hypo
		}
		if set["notes"] {
			d.Notes = strings.TrimSpace(*notes)
		}
		return nil
	})
	if err != nil {
		return err
	}
	d := st.Day(opts.dateStr)
	alert := journal.EvaluateSafety(*d, st.Plan)
	if opts.asJSON {
		return writeJSON(stdout, map[string]any{
			"ok":           true,
			"date":         opts.dateStr,
			"legStatus":    d.LegStatus,
			"sleepHours":   d.SleepHours,
			"hypoglycemia": d.Hypoglycemia,
			"notes":        d.Notes,
			"safety":       alert,
		})
	}
	fmt.Fprintf(stdout, "%s 身体状态已更新: 小腿=%s 睡眠=%.1fh 低血糖=%v 红线=%v\n",
		opts.dateStr, d.LegStatus.Label(), d.SleepHours, d.Hypoglycemia, alert.Triggered)
	return nil
}

// --- 6. checkin ---

func cmdCheckin(opts globalOpts, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "add" {
		return fmt.Errorf("usage: halcyonctl checkin add --weight <kg> [--waist <cm>] [--note \"...\"]")
	}
	fs := flag.NewFlagSet("checkin add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	weight := fs.Float64("weight", 0, "")
	waist := fs.Float64("waist", 0, "")
	note := fs.String("note", "", "")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if *weight < 35 || *weight > 180 {
		return fmt.Errorf("--weight must be in 35..180 kg")
	}
	if *waist != 0 && (*waist < 40 || *waist > 160) {
		return fmt.Errorf("--waist must be in 40..160 cm")
	}
	ck := journal.WeeklyCheckin{
		Date:     opts.dateStr,
		WeightKg: math.Round(*weight*10) / 10,
		WaistCm:  math.Round(*waist*10) / 10,
		Note:     strings.TrimSpace(*note),
	}
	st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
		s.UpsertWeeklyCheckin(ck)
		return nil
	})
	if err != nil {
		return err
	}
	var saved journal.WeeklyCheckin
	for _, c := range st.WeeklyCheckins {
		if c.Date == opts.dateStr {
			saved = c
			break
		}
	}
	if opts.asJSON {
		return writeJSON(stdout, map[string]any{
			"ok":      true,
			"checkin": saved,
			"count":   len(st.WeeklyCheckins),
		})
	}
	fmt.Fprintf(stdout, "已写入里程碑: %s · %.1f kg", saved.Date, saved.WeightKg)
	if saved.WaistCm > 0 {
		fmt.Fprintf(stdout, " · 腰围 %.1f cm", saved.WaistCm)
	}
	fmt.Fprintln(stdout)
	return nil
}

// --- 7. coach ---

func cmdCoach(opts globalOpts, args []string, now time.Time, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: halcyonctl coach <set|clear> [flags]")
	}
	switch args[0] {
	case "set":
		fs := flag.NewFlagSet("coach set", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		workout := fs.String("workout", "", "")
		detail := fs.String("detail", "", "")
		note := fs.String("note", "", "")
		mode := fs.String("mode", "", "")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		set := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
		if len(set) == 0 {
			return fmt.Errorf("at least one of --workout, --detail, --note, --mode is required")
		}
		if set["mode"] && !journal.ValidCoachMode(*mode) {
			return fmt.Errorf("invalid --mode %q (expected normal|exam_care|recovery)", *mode)
		}

		st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			d := s.Day(opts.dateStr)
			if d.Coach == nil {
				d.Coach = &journal.CoachDirective{}
			}
			if set["workout"] {
				d.Coach.WorkoutTitle = strings.TrimSpace(*workout)
			}
			if set["detail"] {
				d.Coach.WorkoutDetail = strings.TrimSpace(*detail)
			}
			if set["note"] {
				d.Coach.Note = strings.TrimSpace(*note)
			}
			if set["mode"] {
				d.Coach.Mode = strings.TrimSpace(*mode)
			}
			if d.Coach.IsEmpty() {
				d.Coach = nil
			} else {
				d.Coach.UpdatedAt = now.Format(time.RFC3339)
			}
			return nil
		})
		if err != nil {
			return err
		}
		coach := st.Day(opts.dateStr).Coach
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":    true,
				"date":  opts.dateStr,
				"coach": coach,
			})
		}
		if coach == nil {
			fmt.Fprintf(stdout, "%s 教练指令已清空\n", opts.dateStr)
		} else {
			fmt.Fprintf(stdout, "%s Cindy 教练指令已更新 [%s]: %s\n", opts.dateStr, coach.BadgeLabel(), coach.WorkoutTitle)
		}
		return nil

	case "clear":
		_, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			s.Day(opts.dateStr).Coach = nil
			return nil
		})
		if err != nil {
			return err
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":    true,
				"date":  opts.dateStr,
				"coach": nil,
			})
		}
		fmt.Fprintf(stdout, "%s 已恢复默认课表\n", opts.dateStr)
		return nil

	default:
		return fmt.Errorf("unknown coach subcommand %q (expected set|clear)", args[0])
	}
}

// --- 7b. mealplan ---

func parsePipePlannedMeal(raw string) (journal.PlannedMeal, error) {
	parts := strings.Split(raw, "|")
	if len(parts) < 2 {
		return journal.PlannedMeal{}, fmt.Errorf("invalid --meal %q (expected \"时段|菜名|简短说明\")", raw)
	}
	pm := journal.PlannedMeal{
		Slot:  strings.TrimSpace(parts[0]),
		Title: strings.TrimSpace(parts[1]),
	}
	if len(parts) >= 3 {
		pm.Detail = strings.TrimSpace(strings.Join(parts[2:], "|"))
	}
	if pm.Slot == "" || pm.Title == "" {
		return journal.PlannedMeal{}, fmt.Errorf("invalid --meal %q: slot and title are required", raw)
	}
	return pm, nil
}

func parsePipeGrocery(raw string, bought bool) (journal.GroceryItem, error) {
	parts := strings.Split(raw, "|")
	name := strings.TrimSpace(parts[0])
	if name == "" {
		return journal.GroceryItem{}, fmt.Errorf("invalid grocery item %q: name is required", raw)
	}
	var note string
	if len(parts) >= 2 {
		note = strings.TrimSpace(strings.Join(parts[1:], "|"))
	}
	return journal.GroceryItem{
		Name:   name,
		Note:   note,
		Bought: bought,
	}, nil
}

func cmdMealPlan(opts globalOpts, args []string, now time.Time, stdout io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: halcyonctl mealplan <set|show|clear> [flags]")
	}
	switch args[0] {
	case "set":
		fs := flag.NewFlagSet("mealplan set", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		var meals stringSliceFlag
		var groceries stringSliceFlag
		var boughts stringSliceFlag
		fs.Var(&meals, "meal", "时段|菜名|简短说明（可重复）")
		fs.Var(&groceries, "grocery", "食材名|备注（可重复）")
		fs.Var(&boughts, "bought", "已购食材名|备注（可重复）")
		headline := fs.String("headline", "", "顶部副标题")
		footnote := fs.String("footnote", "", "底部轻提示")
		jsonInput := fs.String("json-input", "", "直接传入 MealPlanHint JSON")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		set := map[string]bool{}
		fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
		if len(set) == 0 {
			return fmt.Errorf("at least one flag (--meal, --grocery, --bought, --headline, --footnote, --json-input) is required")
		}

		var nextPlan *journal.MealPlanHint
		if set["json-input"] {
			var parsed journal.MealPlanHint
			if err := json.Unmarshal([]byte(*jsonInput), &parsed); err != nil {
				return fmt.Errorf("parse --json-input: %w", err)
			}
			nextPlan = &parsed
		}

		var parsedMeals []journal.PlannedMeal
		for _, m := range meals {
			pm, err := parsePipePlannedMeal(m)
			if err != nil {
				return err
			}
			parsedMeals = append(parsedMeals, pm)
		}
		var parsedGroceries []journal.GroceryItem
		for _, g := range groceries {
			gi, err := parsePipeGrocery(g, false)
			if err != nil {
				return err
			}
			parsedGroceries = append(parsedGroceries, gi)
		}
		for _, b := range boughts {
			gi, err := parsePipeGrocery(b, true)
			if err != nil {
				return err
			}
			parsedGroceries = append(parsedGroceries, gi)
		}

		st, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			if nextPlan != nil {
				s.MealPlan = nextPlan
			}
			if s.MealPlan == nil {
				s.MealPlan = &journal.MealPlanHint{}
			}
			if set["meal"] {
				s.MealPlan.Meals = parsedMeals
			}
			if set["grocery"] || set["bought"] {
				s.MealPlan.Groceries = parsedGroceries
			}
			if set["headline"] {
				s.MealPlan.Headline = strings.TrimSpace(*headline)
			}
			if set["footnote"] {
				s.MealPlan.Footnote = strings.TrimSpace(*footnote)
			}
			if s.MealPlan.IsEmpty() {
				s.MealPlan = nil
			} else {
				s.MealPlan.UpdatedAt = now.Format(time.RFC3339)
			}
			return nil
		})
		if err != nil {
			return err
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":       true,
				"mealPlan": st.MealPlan,
			})
		}
		if st.MealPlan == nil {
			fmt.Fprintln(stdout, "饮食预告与备菜清单已清空")
			return nil
		}
		fmt.Fprintf(stdout, "已更新饮食预告：%d 顿待吃 · %d 项备菜\n", len(st.MealPlan.Meals), len(st.MealPlan.Groceries))
		return nil

	case "show":
		st, err := journal.Load(opts.journalPath)
		if err != nil {
			return err
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"mealPlan": st.MealPlan,
			})
		}
		if st.MealPlan == nil || st.MealPlan.IsEmpty() {
			fmt.Fprintln(stdout, "暂无饮食预告与备菜清单")
			return nil
		}
		if st.MealPlan.Headline != "" {
			fmt.Fprintf(stdout, "预告主题: %s\n", st.MealPlan.Headline)
		}
		if len(st.MealPlan.Meals) > 0 {
			fmt.Fprintln(stdout, "接下来吃什么:")
			for _, m := range st.MealPlan.Meals {
				if m.Detail != "" {
					fmt.Fprintf(stdout, "  [%s] %s — %s\n", m.Slot, m.Title, m.Detail)
				} else {
					fmt.Fprintf(stdout, "  [%s] %s\n", m.Slot, m.Title)
				}
			}
		}
		if len(st.MealPlan.Groceries) > 0 {
			fmt.Fprintln(stdout, "备菜清单:")
			for _, g := range st.MealPlan.Groceries {
				mark := "[ ]"
				if g.Bought {
					mark = "[x]"
				}
				if g.Note != "" {
					fmt.Fprintf(stdout, "  %s %s（%s）\n", mark, g.Name, g.Note)
				} else {
					fmt.Fprintf(stdout, "  %s %s\n", mark, g.Name)
				}
			}
		}
		fmt.Fprintf(stdout, "提示: %s\n", st.MealPlan.EffectiveFootnote())
		return nil

	case "clear":
		_, err := journal.Update(opts.journalPath, func(s *journal.Store) error {
			s.MealPlan = nil
			return nil
		})
		if err != nil {
			return err
		}
		if opts.asJSON {
			return writeJSON(stdout, map[string]any{
				"ok":       true,
				"mealPlan": nil,
			})
		}
		fmt.Fprintln(stdout, "已清空饮食预告与备菜清单")
		return nil

	default:
		return fmt.Errorf("unknown mealplan subcommand %q (expected set|show|clear)", args[0])
	}
}

// --- 8. poster ---

func cmdPoster(opts globalOpts, targetDate time.Time, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("poster", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	hideWeight := fs.Bool("hide-weight", true, "hide weight sprint ruler")
	outPath := fs.String("out", "", "output PNG path")
	if err := fs.Parse(args); err != nil {
		return err
	}

	st, err := journal.Load(opts.journalPath)
	if err != nil {
		return err
	}
	day := st.Day(opts.dateStr)
	plan := st.Plan
	snap, _ := health.LoadDir(opts.syncDir)
	hDay, _, hasHealth := snap.DayOrLatest(opts.dateStr)
	sprint := journal.ComputeSprint(targetDate, plan, st.WeeklyCheckins, day.LegStatus)

	data := poster.Data{
		DateDot:       targetDate.Format("2006.01.02"),
		DateISO:       opts.dateStr,
		DayIndex:      sprint.DayIndex,
		DurationDays:  plan.DurationDays,
		ActiveCal:     hDay.ActiveCalories,
		Steps:         hDay.Steps,
		DistanceKm:    hDay.DistanceKm,
		Flights:       hDay.FlightsClimbed,
		HasHealth:     hasHealth,
		CardioDone:    day.CardioDone,
		StretchDone:   day.StretchDone,
		StrengthDone:  day.Strength.AllDone(),
		WaterMl:       day.WaterMl,
		HideWeight:    *hideWeight,
		CurrentWeight: sprint.CurrentWeight,
		TargetMinKg:   plan.TargetMinKg,
		Phase:         sprint.Phase,
		RemainingDays: sprint.RemainingDays,
		ProgressRatio: sprint.ProgressRatio,
	}

	img, pngBytes, err := poster.RenderPNG(data)
	if err != nil {
		return err
	}

	dst := strings.TrimSpace(*outPath)
	if dst == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dst = filepath.Join(home, "Desktop", fmt.Sprintf("Halcyon-%s.png", opts.dateStr))
	}
	if err := poster.WriteFileAtomic(dst, pngBytes, 0o644); err != nil {
		return err
	}

	if opts.asJSON {
		return writeJSON(stdout, map[string]any{
			"ok":         true,
			"date":       opts.dateStr,
			"path":       dst,
			"width":      img.Bounds().Dx(),
			"height":     img.Bounds().Dy(),
			"bytes":      len(pngBytes),
			"hideWeight": *hideWeight,
		})
	}
	fmt.Fprintln(stdout, dst)
	return nil
}

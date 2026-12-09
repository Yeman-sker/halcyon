package journal

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// LegStatus captures calf/knee feedback for safety red-line monitoring.
type LegStatus string

const (
	LegNormal       LegStatus = "normal"
	LegMildSoreness LegStatus = "mild_soreness"
	LegSharpPain    LegStatus = "sharp_pain"
)

func (s LegStatus) Label() string {
	switch s {
	case LegMildSoreness:
		return "轻微酸胀"
	case LegSharpPain:
		return "刺痛预警"
	default:
		return "状态正常"
	}
}

// PlanConfig mirrors fat-loss-plan.md so Halcyon and Cindy share one contract.
type PlanConfig struct {
	StartDate        string  `json:"startDate"`
	DurationDays     int     `json:"durationDays"`
	HeightCm         float64 `json:"heightCm"`
	InitialWeightKg  float64 `json:"initialWeightKg"`
	TargetMinKg      float64 `json:"targetMinKg"`
	TargetMaxKg      float64 `json:"targetMaxKg"`
	CalorieFloor     int     `json:"calorieFloor"`
	CalorieTargetMin int     `json:"calorieTargetMin"`
	CalorieTargetMax int     `json:"calorieTargetMax"`
	ProteinMinG      int     `json:"proteinMinG"`
	ProteinMaxG      int     `json:"proteinMaxG"`
	WaterMinMl       int     `json:"waterMinMl"`
	WaterMaxMl       int     `json:"waterMaxMl"`
	ActiveCalMin     int     `json:"activeCalMin"`
	ActiveCalMax     int     `json:"activeCalMax"`
	MinSleepHours    float64 `json:"minSleepHours"`
}

// Phase2ThresholdKg returns the weight threshold (initial − 5 kg) below which
// Phase 2 unlocks when calves are pain-free.
func (p PlanConfig) Phase2ThresholdKg() float64 {
	if p.InitialWeightKg <= 5 {
		return 79.0
	}
	return math.Round((p.InitialWeightKg-5.0)*10) / 10
}

// DefaultPlan returns the campus 60-day sprint parameters from fat-loss-plan.md.
func DefaultPlan() PlanConfig {
	return PlanConfig{
		StartDate:        "2026-12-08",
		DurationDays:     60,
		HeightCm:         170,
		InitialWeightKg:  84.0,
		TargetMinKg:      74.0,
		TargetMaxKg:      76.0,
		CalorieFloor:     1400,
		CalorieTargetMin: 1500,
		CalorieTargetMax: 1600,
		ProteinMinG:      110,
		ProteinMaxG:      130,
		WaterMinMl:       2500,
		WaterMaxMl:       3000,
		ActiveCalMin:     500,
		ActiveCalMax:     700,
		MinSleepHours:    7.5,
	}
}

// MealEntry records a single meal or supplement intake, optionally with
// archived real-world meal photos and a brief Cindy review note.
type MealEntry struct {
	ID       string   `json:"id"`
	Slot     string   `json:"slot"` // 早餐 / 午餐 / 晚餐 / 加餐 / 饮品
	Name     string   `json:"name"`
	Calories int      `json:"calories"`
	ProteinG int      `json:"proteinG"`
	LoggedAt string   `json:"loggedAt"` // HH:MM
	Photos   []string `json:"photos,omitempty"`
	Note     string   `json:"note,omitempty"`
}

const DefaultMealPlanFootnote = "轻提示 · 到点再和 Cindy 微调"

// PlannedMeal describes an upcoming meal suggestion synced from Cindy.
type PlannedMeal struct {
	Slot   string `json:"slot"`             // 如 "今晚" / "明早" / "明午" / "明晚"
	Title  string `json:"title"`            // 如 "番茄虾仁老豆腐蛋锅"
	Detail string `json:"detail,omitempty"` // 极简 1 行提示
}

// GroceryItem describes a single prep/shopping reminder toggleable in the GUI.
type GroceryItem struct {
	Name   string `json:"name"`             // 如 "嫩牛肉卷 / 巴沙鱼柳"
	Note   string `json:"note,omitempty"`   // 如 "明早盒马买，当天清"
	Bought bool   `json:"bought,omitempty"` // 支持在 GUI 点击勾选
}

// MealPlanHint stores top-level upcoming meal & grocery guidance that persists
// across midnight rollover until updated or cleared.
type MealPlanHint struct {
	Headline  string        `json:"headline,omitempty"`
	Meals     []PlannedMeal `json:"meals,omitempty"`
	Groceries []GroceryItem `json:"groceries,omitempty"`
	Footnote  string        `json:"footnote,omitempty"`
	UpdatedAt string        `json:"updatedAt,omitempty"`
}

// IsEmpty reports whether the meal plan has no meals, groceries, or headline.
func (m *MealPlanHint) IsEmpty() bool {
	if m == nil {
		return true
	}
	return len(m.Meals) == 0 && len(m.Groceries) == 0 && strings.TrimSpace(m.Headline) == ""
}

// EffectiveFootnote returns the custom footnote or the gentle default hint.
func (m *MealPlanHint) EffectiveFootnote() string {
	if m != nil && strings.TrimSpace(m.Footnote) != "" {
		return strings.TrimSpace(m.Footnote)
	}
	return DefaultMealPlanFootnote
}

// StrengthChecklist tracks the 15-minute no-jump bedtime strength routine.
type StrengthChecklist struct {
	Squats  bool `json:"squats"`  // 徒手深蹲 3×15
	Pushups bool `json:"pushups"` // 俯卧撑（或跪姿）3×12
	Plank   bool `json:"plank"`   // 平板支撑 3×45s
}

func (s StrengthChecklist) CompletedCount() int {
	n := 0
	if s.Squats {
		n++
	}
	if s.Pushups {
		n++
	}
	if s.Plank {
		n++
	}
	return n
}

func (s StrengthChecklist) AllDone() bool {
	return s.Squats && s.Pushups && s.Plank
}

const (
	CoachModeNormal   = "normal"
	CoachModeExamCare = "exam_care"
	CoachModeRecovery = "recovery"
)

// CoachDirective stores optional daily coaching overrides written by Cindy.
// All fields use omitempty so existing journals remain 100% compatible.
type CoachDirective struct {
	WorkoutTitle  string `json:"workoutTitle,omitempty"`  // Overrides today's default workout title when non-empty
	WorkoutDetail string `json:"workoutDetail,omitempty"` // Overrides today's default workout subtitle/guidance
	Note          string `json:"note,omitempty"`          // Short restrained coach reminder from Cindy
	Mode          string `json:"mode,omitempty"`          // normal / exam_care / recovery
	UpdatedAt     string `json:"updatedAt,omitempty"`
}

// ValidCoachMode reports whether mode is empty or one of the supported values.
func ValidCoachMode(mode string) bool {
	switch strings.TrimSpace(mode) {
	case "", CoachModeNormal, CoachModeExamCare, CoachModeRecovery:
		return true
	default:
		return false
	}
}

// IsEmpty reports whether the directive has no active overrides or notes.
func (c *CoachDirective) IsEmpty() bool {
	if c == nil {
		return true
	}
	mode := strings.TrimSpace(c.Mode)
	return strings.TrimSpace(c.WorkoutTitle) == "" &&
		strings.TrimSpace(c.WorkoutDetail) == "" &&
		strings.TrimSpace(c.Note) == "" &&
		(mode == "" || mode == CoachModeNormal)
}

// BadgeLabel returns the compact badge label shown on the Today workout card.
func (c *CoachDirective) BadgeLabel() string {
	if c == nil || c.IsEmpty() {
		return ""
	}
	switch strings.TrimSpace(c.Mode) {
	case CoachModeExamCare:
		return "备考保精力"
	case CoachModeRecovery:
		return "恢复降载"
	default:
		return "Cindy 调整"
	}
}

// DayEntry stores daily nutrition, hydration, workout, and recovery logs.
type DayEntry struct {
	Date         string            `json:"date"`
	Meals        []MealEntry       `json:"meals"`
	WaterMl      int               `json:"waterMl"`
	SleepHours   float64           `json:"sleepHours"` // 0 means not logged yet
	CardioDone   bool              `json:"cardioDone"`
	StretchDone  bool              `json:"stretchDone"`
	Strength     StrengthChecklist `json:"strength"`
	LegStatus    LegStatus         `json:"legStatus"`
	Hypoglycemia bool              `json:"hypoglycemia"`
	Notes        string            `json:"notes,omitempty"`
	Coach        *CoachDirective   `json:"coach,omitempty"`
}

// AddMeal appends a meal entry and returns it.
func (d *DayEntry) AddMeal(slot, name string, cal, pro int, loggedAt string) MealEntry {
	if strings.TrimSpace(loggedAt) == "" {
		loggedAt = time.Now().Format("15:04")
	}
	m := MealEntry{
		ID:       fmt.Sprintf("m-%d", time.Now().UnixNano()),
		Slot:     strings.TrimSpace(slot),
		Name:     strings.TrimSpace(name),
		Calories: cal,
		ProteinG: pro,
		LoggedAt: strings.TrimSpace(loggedAt),
	}
	d.Meals = append(d.Meals, m)
	return m
}

// FindMeal returns a pointer to the meal matching id, or nil if absent.
func (d *DayEntry) FindMeal(id string) *MealEntry {
	for i := range d.Meals {
		if d.Meals[i].ID == id {
			return &d.Meals[i]
		}
	}
	return nil
}

// RemoveMeal removes the meal matching id and reports whether one was deleted.
func (d *DayEntry) RemoveMeal(id string) bool {
	out := d.Meals[:0]
	removed := false
	for _, m := range d.Meals {
		if m.ID == id && !removed {
			removed = true
			continue
		}
		out = append(out, m)
	}
	d.Meals = out
	return removed
}

// TotalCalories sums meal calories for the day.
func (d DayEntry) TotalCalories() int {
	total := 0
	for _, m := range d.Meals {
		total += m.Calories
	}
	return total
}

// TotalProtein sums meal protein (grams) for the day.
func (d DayEntry) TotalProtein() int {
	total := 0
	for _, m := range d.Meals {
		total += m.ProteinG
	}
	return total
}

// WeeklyCheckin records Monday fasting weight and waist measurements.
type WeeklyCheckin struct {
	Week     int     `json:"week"`
	Date     string  `json:"date"`
	WeightKg float64 `json:"weightKg"`
	WaistCm  float64 `json:"waistCm,omitempty"`
	Note     string  `json:"note,omitempty"`
}

// Store is the persisted JSON document shared with Cindy.
type Store struct {
	Version        int                  `json:"version"`
	UpdatedAt      string               `json:"updatedAt"`
	Plan           PlanConfig           `json:"plan"`
	Days           map[string]*DayEntry `json:"days"`
	WeeklyCheckins []WeeklyCheckin      `json:"weeklyCheckins"`
	MealPlan       *MealPlanHint        `json:"mealPlan,omitempty"`

	migrated bool
}

// Migrated reports whether Load upgraded an untouched legacy default baseline.
func (s *Store) Migrated() bool {
	return s != nil && s.migrated
}

// DefaultJournalPath returns the shared iCloud HealthSync journal path.
func DefaultJournalPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "halcyon-journal.json"
	}
	return filepath.Join(home, "Library", "Mobile Documents", "iCloud~is~workflow~my~workflows", "Documents", "HealthSync", "halcyon-journal.json")
}

// NewDefault creates a fresh journal seeded with the initial plan and baseline.
func NewDefault() *Store {
	plan := DefaultPlan()
	return &Store{
		Version:   1,
		UpdatedAt: time.Now().Format(time.RFC3339),
		Plan:      plan,
		Days:      map[string]*DayEntry{},
		WeeklyCheckins: []WeeklyCheckin{
			{
				Week:     0,
				Date:     plan.StartDate,
				WeightKg: plan.InitialWeightKg,
				WaistCm:  0,
				Note:     "建档（第一阶段过渡期：护小腿优先）",
			},
		},
	}
}

// Load reads the JSON journal from path, returning a seeded default store if
// the file does not exist yet.
func Load(path string) (*Store, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return NewDefault(), nil
		}
		return nil, err
	}
	var st Store
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("parse journal: %w", err)
	}
	st.normalize()
	return &st, nil
}

func (s *Store) normalize() {
	def := DefaultPlan()
	if s.Version == 0 {
		s.Version = 1
	}
	if s.Plan.StartDate == "" {
		s.Plan = def
	}
	// Safely migrate the untouched legacy 80.0 / 70-72 kg default baseline to
	// the corrected 84.0 / 74-76 kg profile without ever altering user-logged
	// daily records or manual weight check-ins.
	if s.Plan.HeightCm == 170 && s.Plan.InitialWeightKg == 80.0 && s.Plan.TargetMinKg == 70.0 && s.Plan.TargetMaxKg == 72.0 {
		s.Plan.InitialWeightKg = def.InitialWeightKg
		s.Plan.TargetMinKg = def.TargetMinKg
		s.Plan.TargetMaxKg = def.TargetMaxKg
		s.migrated = true
		if len(s.WeeklyCheckins) == 1 &&
			s.WeeklyCheckins[0].Week == 0 &&
			s.WeeklyCheckins[0].Date == s.Plan.StartDate &&
			s.WeeklyCheckins[0].WeightKg == 80.0 &&
			s.WeeklyCheckins[0].WaistCm == 0 {
			s.WeeklyCheckins[0].WeightKg = def.InitialWeightKg
		}
	}
	if s.Plan.DurationDays <= 0 {
		s.Plan.DurationDays = def.DurationDays
	}
	if s.Plan.MinSleepHours <= 0 {
		s.Plan.MinSleepHours = def.MinSleepHours
	}
	if s.Plan.CalorieTargetMin <= 0 {
		s.Plan.CalorieTargetMin = def.CalorieTargetMin
		s.Plan.CalorieTargetMax = def.CalorieTargetMax
		s.Plan.CalorieFloor = def.CalorieFloor
	}
	if s.Plan.ProteinMinG <= 0 {
		s.Plan.ProteinMinG = def.ProteinMinG
		s.Plan.ProteinMaxG = def.ProteinMaxG
	}
	if s.Plan.WaterMinMl <= 0 {
		s.Plan.WaterMinMl = def.WaterMinMl
		s.Plan.WaterMaxMl = def.WaterMaxMl
	}
	if s.Plan.ActiveCalMin <= 0 {
		s.Plan.ActiveCalMin = def.ActiveCalMin
		s.Plan.ActiveCalMax = def.ActiveCalMax
	}
	if s.Days == nil {
		s.Days = map[string]*DayEntry{}
	}
	for date, entry := range s.Days {
		if entry == nil {
			s.Days[date] = &DayEntry{Date: date, LegStatus: LegNormal}
			continue
		}
		if entry.Date == "" {
			entry.Date = date
		}
		if entry.LegStatus == "" {
			entry.LegStatus = LegNormal
		}
		if entry.Coach != nil && entry.Coach.IsEmpty() {
			entry.Coach = nil
		}
	}
	if s.MealPlan != nil && s.MealPlan.IsEmpty() {
		s.MealPlan = nil
	}
	if len(s.WeeklyCheckins) == 0 {
		s.WeeklyCheckins = []WeeklyCheckin{
			{
				Week:     0,
				Date:     s.Plan.StartDate,
				WeightKg: s.Plan.InitialWeightKg,
				Note:     "建档（第一阶段过渡期：护小腿优先）",
			},
		}
	}
	sort.Slice(s.WeeklyCheckins, func(i, j int) bool {
		if s.WeeklyCheckins[i].Date != s.WeeklyCheckins[j].Date {
			return s.WeeklyCheckins[i].Date < s.WeeklyCheckins[j].Date
		}
		return s.WeeklyCheckins[i].Week < s.WeeklyCheckins[j].Week
	})
}

// Save writes the journal atomically under a same-directory flock so Halcyon
// GUI and halcyonctl never corrupt the shared iCloud Drive JSON file.
func (s *Store) Save(path string) error {
	return withFileLock(path, func() error {
		return s.saveUnlocked(path)
	})
}

// Update atomically loads the latest on-disk journal under an exclusive flock,
// applies fn to mutate it, and writes it back via temp-file rename. Concurrent
// GUI actions and halcyonctl commands never overwrite each other's changes.
func Update(path string, fn func(*Store) error) (*Store, error) {
	var updated *Store
	err := withFileLock(path, func() error {
		st, err := Load(path)
		if err != nil {
			return err
		}
		if err := fn(st); err != nil {
			return err
		}
		if err := st.saveUnlocked(path); err != nil {
			return err
		}
		updated = st
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Store) saveUnlocked(path string) error {
	s.normalize()
	s.UpdatedAt = time.Now().Format(time.RFC3339)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".halcyon-journal-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// Day returns the DayEntry for date, creating an initialized entry if absent.
func (s *Store) Day(date string) *DayEntry {
	if s.Days == nil {
		s.Days = map[string]*DayEntry{}
	}
	d, ok := s.Days[date]
	if !ok || d == nil {
		d = &DayEntry{
			Date:      date,
			LegStatus: LegNormal,
		}
		s.Days[date] = d
	}
	if d.LegStatus == "" {
		d.LegStatus = LegNormal
	}
	return d
}

// UpsertWeeklyCheckin inserts or updates a Monday fasting check-in by date.
func (s *Store) UpsertWeeklyCheckin(c WeeklyCheckin) {
	c.Date = strings.TrimSpace(c.Date)
	if c.Date == "" {
		c.Date = time.Now().Format("2006-01-02")
	}
	if c.Week <= 0 {
		if start, err := time.Parse("2006-01-02", s.Plan.StartDate); err == nil {
			if dt, err := time.Parse("2006-01-02", c.Date); err == nil {
				diff := int(dt.Sub(start).Hours() / 24)
				if diff > 0 {
					c.Week = int(math.Ceil(float64(diff) / 7.0))
				}
			}
		}
	}
	for i := range s.WeeklyCheckins {
		if s.WeeklyCheckins[i].Date == c.Date {
			s.WeeklyCheckins[i] = c
			return
		}
	}
	s.WeeklyCheckins = append(s.WeeklyCheckins, c)
	sort.Slice(s.WeeklyCheckins, func(i, j int) bool {
		return s.WeeklyCheckins[i].Date < s.WeeklyCheckins[j].Date
	})
}

// SafetyAlert describes whether any stop-loss red line is triggered.
type SafetyAlert struct {
	Triggered bool
	Reasons   []string
	Action    string
}

// EvaluateSafety checks the three stop-loss rules from fat-loss-plan.md.
func EvaluateSafety(day DayEntry, plan PlanConfig) SafetyAlert {
	var reasons []string
	if day.LegStatus == LegSharpPain {
		reasons = append(reasons, "关节/骨骼刺痛预警（膝盖、胫骨前缘或跟腱尖锐痛感）")
	}
	if day.Hypoglycemia {
		reasons = append(reasons, "低血糖 / 代谢报警（头晕、眼前发黑、手抖或心慌）")
	}
	if day.SleepHours > 0 && day.SleepHours < plan.MinSleepHours {
		reasons = append(reasons, fmt.Sprintf("昨晚睡眠仅 %.1fh（低于 %.1fh 恢复红线）", day.SleepHours, plan.MinSleepHours))
	}
	if len(reasons) == 0 {
		return SafetyAlert{}
	}
	return SafetyAlert{
		Triggered: true,
		Reasons:   reasons,
		Action:    "触发安全红线：建议立刻停练 2 天，或上调碳水/热量摄入 200–300 kcal",
	}
}

// DaySchedule describes the campus workout and calf-protection protocol for a weekday.
type DaySchedule struct {
	WeekdayCN    string
	Title        string
	Duration     string
	IsRestDay    bool
	Summary      string
	Steps        []string
	CalfAdvisory string
	GearReminder string
}

// ScheduleForWeekday maps the day of week and phase (1 or 2) to the exact plan.
func ScheduleForWeekday(w time.Weekday, phase int, leg LegStatus) DaySchedule {
	names := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	dayName := names[int(w)%7]

	calfBase := "全脚掌轻柔落地、小步幅高步频；跑前 5min 活动脚踝与慢提踵，跑后扶墙拉伸小腿肚与比目鱼肌（每侧 30s×2–3 组）。"
	if leg == LegMildSoreness {
		calfBase = "今日小腿轻微酸胀：严禁硬跑，优先切换为纯大步快走（心率 130+），并加做 1 组比目鱼肌深度拉伸。"
	} else if leg == LegSharpPain {
		calfBase = "已触发刺痛预警：今日强制停跑与停爬楼，冰敷/休息 2 天观察，切勿带伤硬撑。"
	}

	switch w {
	case time.Monday, time.Wednesday, time.Friday:
		if phase >= 2 {
			return DaySchedule{
				WeekdayCN:    dayName,
				Title:        "操场有氧 · 进阶慢跑 / 变速跑",
				Duration:     "55–60 分钟",
				Summary:      "第二阶段强化燃脂：连续慢跑 45–55 分钟，或间歇变速跑（快跑 1min + 慢走/慢跑 2min × 8–10 组）。",
				Steps:        []string{"热身 10 分钟（快走 + 脚踝动态活动）", "主训 40–45 分钟（连续慢跑或间歇变速）", "冷身慢走 10 分钟 + 小腿与比目鱼肌拉伸"},
				CalfAdvisory: calfBase,
				GearReminder: "厚底缓震慢跑鞋 · 每 15 分钟切换一次操场跑向",
			}
		}
		return DaySchedule{
			WeekdayCN:    dayName,
			Title:        "操场有氧 · 走跑交替 / 高配速快走",
			Duration:     "60 分钟",
			Summary:      "第一阶段护小腿过渡：慢跑 100–200m + 快走 200–300m 循环，小腿发紧即切纯大步快走（心率 130+）。",
			Steps:        []string{"前 10 分钟：大步快走热身 + 勾脚尖走与慢提踵", "中间 40 分钟：走跑交替（或纯高配速大步快走）", "最后 10 分钟：慢走冷身 + 10 分钟扶墙拉伸"},
			CalfAdvisory: calfBase,
			GearReminder: "厚底缓震慢跑鞋 · 每 15 分钟换一次操场方向护膝",
		}
	case time.Tuesday, time.Thursday, time.Saturday:
		return DaySchedule{
			WeekdayCN:    dayName,
			Title:        "爬楼梯（只上不下）+ 操场排酸",
			Duration:     "55 分钟",
			Summary:      "30 分钟爬楼高效燃脂，严守「只上不下」乘电梯下楼；若无电梯楼则直接改为操场 60 分钟高配速快走。",
			Steps:        []string{"热身 5 分钟：活动膝踝关节、缓慢起阶", "爬楼梯 30 分钟：全脚掌踩实、只上不下（电梯下楼）", "操场排酸 20–25 分钟：轻松快走 + 小腿充分拉伸"},
			CalfAdvisory: calfBase,
			GearReminder: "厚底缓震鞋 · 绝对禁止徒步下楼梯伤膝盖",
		}
	default:
		return DaySchedule{
			WeekdayCN:    dayName,
			Title:        "完全休息与深层拉伸日",
			Duration:     "自主恢复",
			IsRestDay:    true,
			Summary:      "给肌肉、肌腱与中枢神经留出修复窗口，严守饮食红线，睡足 7.5 小时以上迎接周一空腹复盘。",
			Steps:        []string{"全身轻柔拉伸 15–20 分钟（重点放松小腿与髋屈肌）", "保持 2500–3000ml 饮水与高蛋白清淡饮食", "23:00 前入睡，准备明早空腹体重与腰围复盘"},
			CalfAdvisory: "今日无有氧负荷，可温和滚压/拉伸小腿三头肌，促进乳酸与微损伤修复。",
			GearReminder: "明日周一早晨记得空腹记录体重与腰围",
		}
	}
}

// EffectiveDaySchedule merges the weekday default workout protocol with any
// dynamic CoachDirective written by Cindy for the day.
type EffectiveDaySchedule struct {
	Base          DaySchedule
	Title         string
	Detail        string
	Duration      string
	Note          string
	Mode          string
	Badge         string
	CoachOverride bool
}

// EffectiveSchedule returns the concise daily workout title, subtitle, and
// optional Cindy coach override/note for the given weekday and day entry.
func EffectiveSchedule(w time.Weekday, phase int, day DayEntry) EffectiveDaySchedule {
	base := ScheduleForWeekday(w, phase, day.LegStatus)
	var hero, sub, dur string
	switch w {
	case time.Monday, time.Wednesday, time.Friday:
		if phase >= 2 {
			hero, sub, dur = "操场进阶慢跑 55m", "连续慢跑或间歇变速 · 穿缓震鞋", "55 min"
		} else {
			hero, sub, dur = "操场走跑交替 60m", "全脚掌落地 · 小步高频 · 穿缓震鞋", "60 min"
		}
	case time.Tuesday, time.Thursday, time.Saturday:
		hero, sub, dur = "爬楼 30m + 排酸 25m", "只上不下 · 电梯下楼 · 穿缓震鞋", "55 min"
	default:
		hero, sub, dur = "完全休息与拉伸", "全身放松 · 保证 7.5h 睡眠", "恢复日"
	}

	eff := EffectiveDaySchedule{
		Base:     base,
		Title:    hero,
		Detail:   sub,
		Duration: dur,
		Mode:     CoachModeNormal,
	}
	if day.Coach != nil && !day.Coach.IsEmpty() {
		eff.CoachOverride = true
		eff.Badge = day.Coach.BadgeLabel()
		if m := strings.TrimSpace(day.Coach.Mode); m != "" {
			eff.Mode = m
		}
		if t := strings.TrimSpace(day.Coach.WorkoutTitle); t != "" {
			eff.Title = t
		}
		if d := strings.TrimSpace(day.Coach.WorkoutDetail); d != "" {
			eff.Detail = d
		}
		eff.Note = strings.TrimSpace(day.Coach.Note)
	}
	return eff
}

// SprintSummary captures overall progress along the 60-day journey.
type SprintSummary struct {
	DayIndex       int
	RemainingDays  int
	EndDate        string
	CurrentWeight  float64
	LostKg         float64
	ToTargetMaxKg  float64
	BMI            float64
	Phase          int
	PhaseName      string
	PhaseNote      string
	ProgressRatio  float64
	LatestWaistCm  float64
}

// ComputeSprint derives the 60-day sprint stats from plan + check-ins.
func ComputeSprint(today time.Time, plan PlanConfig, checkins []WeeklyCheckin, leg LegStatus) SprintSummary {
	start, err := time.Parse("2006-01-02", plan.StartDate)
	if err != nil {
		start = today
	}
	todayDate := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	startDate := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)

	dayIdx := int(todayDate.Sub(startDate).Hours()/24) + 1
	if dayIdx < 1 {
		dayIdx = 1
	}
	if dayIdx > plan.DurationDays {
		dayIdx = plan.DurationDays
	}
	remaining := plan.DurationDays - dayIdx
	if remaining < 0 {
		remaining = 0
	}
	endDate := startDate.AddDate(0, 0, plan.DurationDays-1).Format("2006-01-02")

	currentWeight := plan.InitialWeightKg
	var latestWaist float64
	for _, c := range checkins {
		if c.WeightKg > 0 {
			currentWeight = c.WeightKg
		}
		if c.WaistCm > 0 {
			latestWaist = c.WaistCm
		}
	}
	lost := plan.InitialWeightKg - currentWeight
	toTarget := currentWeight - plan.TargetMaxKg
	if toTarget < 0 {
		toTarget = 0
	}
	heightM := plan.HeightCm / 100.0
	bmi := 0.0
	if heightM > 0 {
		bmi = currentWeight / (heightM * heightM)
	}

	threshold := plan.Phase2ThresholdKg()
	phase := 1
	phaseName := "第一阶段 · 破冰降重与护小腿适应期"
	phaseNote := fmt.Sprintf("第 1–3 周目标减重 6–8 斤；体重降至 %.0fkg 以下且小腿无不适时升级第二阶段。", threshold)
	if currentWeight < threshold && leg == LegNormal {
		phase = 2
		phaseName = "第二阶段 · 突破平台与冲刺期"
		phaseNote = fmt.Sprintf("已达 <%.0fkg 且下肢无不适条件，可逐步过渡至 45–55 分钟连续慢跑与每周 2 次间歇变速跑。", threshold)
	}

	ratio := float64(dayIdx) / float64(max(plan.DurationDays, 1))
	if ratio > 1 {
		ratio = 1
	}

	return SprintSummary{
		DayIndex:      dayIdx,
		RemainingDays: remaining,
		EndDate:       endDate,
		CurrentWeight: currentWeight,
		LostKg:        lost,
		ToTargetMaxKg: toTarget,
		BMI:           bmi,
		Phase:         phase,
		PhaseName:     phaseName,
		PhaseNote:     phaseNote,
		ProgressRatio: ratio,
		LatestWaistCm: latestWaist,
	}
}

// MealPreset defines one-click campus meal shortcuts matching fat-loss-plan.md.
type MealPreset struct {
	Slot     string
	Name     string
	Short    string
	Calories int
	ProteinG int
}

var CampusPresets = []MealPreset{
	{Slot: "早餐", Name: "标准早餐（2水煮蛋+无糖豆浆+玉米/红薯）", Short: "标准早餐", Calories: 400, ProteinG: 22},
	{Slot: "午餐", Name: "食堂211午餐（半拳米饭+2过水素菜+大份瘦肉）", Short: "211 午餐", Calories: 600, ProteinG: 42},
	{Slot: "晚餐", Name: "低碳高蛋白晚餐（过水绿叶菜+150g鸡胸/瘦牛）", Short: "高蛋白晚餐", Calories: 450, ProteinG: 45},
	{Slot: "加餐", Name: "即食鸡胸肉（100g 宿舍常备）", Short: "即食鸡胸", Calories: 150, ProteinG: 28},
	{Slot: "加餐", Name: "乳清蛋白粉（1 勺）", Short: "蛋白粉", Calories: 120, ProteinG: 24},
	{Slot: "加餐", Name: "训前纯黑咖啡（无糖无奶）", Short: "黑咖啡", Calories: 5, ProteinG: 0},
	{Slot: "加餐", Name: "训后补碳（半根玉米 / 全麦面包1片）", Short: "轻补碳", Calories: 110, ProteinG: 4},
	{Slot: "加餐", Name: "无糖豆浆 / 脱脂牛奶（300ml）", Short: "无糖豆浆", Calories: 110, ProteinG: 9},
}

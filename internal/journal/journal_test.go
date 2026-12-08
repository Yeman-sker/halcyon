package journal

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestAtomicSaveAndReload(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "halcyon-journal.json")
	st, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file failed: %v", err)
	}
	day := st.Day("2026-12-08")
	day.WaterMl = 2500
	day.SleepHours = 7.0
	day.LegStatus = LegSharpPain
	day.Meals = append(day.Meals, MealEntry{
		ID:       "m1",
		Slot:     "早餐",
		Name:     "水煮蛋+豆浆",
		Calories: 400,
		ProteinG: 22,
		LoggedAt: "08:15",
	})
	st.UpsertWeeklyCheckin(WeeklyCheckin{
		Date:     "2026-12-15",
		WeightKg: 78.6,
		WaistCm:  89.5,
		Note:     "第一周顺利",
	})
	if err := st.Save(path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("Reload failed: %v", err)
	}
	got := reloaded.Day("2026-12-08")
	if got.WaterMl != 2500 || got.TotalCalories() != 400 || got.TotalProtein() != 22 {
		t.Errorf("reloaded day mismatch: %+v", got)
	}
	if len(reloaded.WeeklyCheckins) != 2 || reloaded.WeeklyCheckins[1].WeightKg != 78.6 {
		t.Errorf("reloaded checkins mismatch: %+v", reloaded.WeeklyCheckins)
	}

	alert := EvaluateSafety(*got, reloaded.Plan)
	if !alert.Triggered || len(alert.Reasons) != 2 {
		t.Errorf("expected 2 safety triggers (pain + sleep < 7.5h), got: %+v", alert)
	}
}

func TestScheduleAndSprintPhase(t *testing.T) {
	mon := ScheduleForWeekday(time.Monday, 1, LegNormal)
	if mon.IsRestDay || mon.WeekdayCN != "周一" {
		t.Errorf("Monday schedule unexpected: %+v", mon)
	}
	tue := ScheduleForWeekday(time.Tuesday, 1, LegNormal)
	if tue.IsRestDay || tue.WeekdayCN != "周二" {
		t.Errorf("Tuesday schedule unexpected: %+v", tue)
	}
	sun := ScheduleForWeekday(time.Sunday, 1, LegNormal)
	if !sun.IsRestDay {
		t.Errorf("Sunday should be rest day")
	}

	plan := DefaultPlan()
	if plan.InitialWeightKg != 84.0 || plan.TargetMinKg != 74.0 || plan.TargetMaxKg != 76.0 || plan.Phase2ThresholdKg() != 79.0 {
		t.Fatalf("unexpected default plan: %+v", plan)
	}

	s1 := ComputeSprint(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC), plan, []WeeklyCheckin{{Date: "2026-12-08", WeightKg: 84.0}}, LegNormal)
	if s1.DayIndex != 1 || s1.Phase != 1 {
		t.Errorf("Day 1 sprint mismatch: %+v", s1)
	}
	if math.Abs(s1.BMI-29.0657) > 0.05 {
		t.Errorf("Day 1 BMI = %.2f, want ~29.1", s1.BMI)
	}

	// 79.2 kg is still in Phase 1; dropping below 79.0 kg with normal legs unlocks Phase 2.
	sStill1 := ComputeSprint(time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC), plan, []WeeklyCheckin{{Date: "2026-12-28", WeightKg: 79.2}}, LegNormal)
	if sStill1.Phase != 1 {
		t.Errorf("Expected phase 1 at 79.2kg, got %+v", sStill1)
	}

	s2 := ComputeSprint(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), plan, []WeeklyCheckin{{Date: "2027-01-04", WeightKg: 78.4}}, LegNormal)
	if s2.Phase != 2 {
		t.Errorf("Expected phase 2 below 79kg with normal legs, got %+v", s2)
	}
}

func TestMigrateLegacyDefaultBaselinePreservesUserLogs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "halcyon-journal.json")
	legacyJSON := `{
  "version": 1,
  "updatedAt": "2026-12-08T22:59:36+08:00",
  "plan": {
    "startDate": "2026-12-08",
    "durationDays": 60,
    "heightCm": 170,
    "initialWeightKg": 80,
    "targetMinKg": 70,
    "targetMaxKg": 72,
    "calorieFloor": 1400,
    "calorieTargetMin": 1500,
    "calorieTargetMax": 1600,
    "proteinMinG": 110,
    "proteinMaxG": 130,
    "waterMinMl": 2500,
    "waterMaxMl": 3000,
    "activeCalMin": 500,
    "activeCalMax": 700,
    "minSleepHours": 7.5
  },
  "days": {
    "2026-12-08": {
      "date": "2026-12-08",
      "meals": [
        {"id": "m-1", "slot": "晚餐", "name": "高蛋白晚餐", "calories": 450, "proteinG": 45, "loggedAt": "22:50"}
      ],
      "waterMl": 1000,
      "cardioDone": true,
      "stretchDone": true,
      "strength": {"squats": true, "pushups": true, "plank": true},
      "legStatus": "mild_soreness"
    }
  },
  "weeklyCheckins": [
    {"week": 0, "date": "2026-12-08", "weightKg": 80, "note": "建档（第一阶段过渡期：护小腿优先）"}
  ]
}`
	if err := os.WriteFile(path, []byte(legacyJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	st, err := Load(path)
	if err != nil {
		t.Fatalf("Load legacy journal: %v", err)
	}
	if !st.Migrated() {
		t.Fatalf("expected legacy default baseline to be marked migrated")
	}
	if st.Plan.InitialWeightKg != 84.0 || st.Plan.TargetMinKg != 74.0 || st.Plan.TargetMaxKg != 76.0 {
		t.Fatalf("plan not migrated cleanly: %+v", st.Plan)
	}
	if len(st.WeeklyCheckins) != 1 || st.WeeklyCheckins[0].WeightKg != 84.0 {
		t.Fatalf("initial weekly checkin not migrated: %+v", st.WeeklyCheckins)
	}
	// Verify every user-logged field is preserved verbatim.
	d := st.Day("2026-12-08")
	if d.WaterMl != 1000 || d.TotalCalories() != 450 || !d.CardioDone || !d.Strength.AllDone() || d.LegStatus != LegMildSoreness {
		t.Fatalf("user-logged day data altered during migration: %+v", d)
	}

	// If user already logged a manual check-in, weeklyCheckins must NOT be overwritten.
	manualPath := filepath.Join(t.TempDir(), "manual-journal.json")
	manualJSON := `{
  "version": 1,
  "plan": {"startDate": "2026-12-08", "durationDays": 60, "heightCm": 170, "initialWeightKg": 80, "targetMinKg": 70, "targetMaxKg": 72},
  "days": {},
  "weeklyCheckins": [
    {"week": 0, "date": "2026-12-08", "weightKg": 80},
    {"week": 1, "date": "2026-12-15", "weightKg": 82.8}
  ]
}`
	if err := os.WriteFile(manualPath, []byte(manualJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	st2, err := Load(manualPath)
	if err != nil {
		t.Fatalf("Load manual journal: %v", err)
	}
	if len(st2.WeeklyCheckins) != 2 || st2.WeeklyCheckins[1].WeightKg != 82.8 {
		t.Fatalf("manual weekly checkins were altered: %+v", st2.WeeklyCheckins)
	}
}

func TestCoachDirectiveRoundTripAndEffectiveSchedule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "halcyon-journal.json")
	st, err := Update(path, func(s *Store) error {
		d := s.Day("2026-12-09")
		d.Coach = &CoachDirective{
			WorkoutTitle:  "操场轻松快走 40m",
			WorkoutDetail: "明天考试保精力 · 心率 125 左右即可",
			Note:          "今晚早睡 7.5h，晚饭多补半拳慢碳",
			Mode:          CoachModeExamCare,
			UpdatedAt:     "2026-12-09T09:00:00+08:00",
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Update with coach directive: %v", err)
	}

	reloaded, err := Load(path)
	if err != nil {
		t.Fatalf("Reload with coach directive: %v", err)
	}
	day := reloaded.Day("2026-12-09")
	if day.Coach == nil || day.Coach.Mode != CoachModeExamCare || day.Coach.BadgeLabel() != "备考保精力" {
		t.Fatalf("unexpected coach directive: %+v", day.Coach)
	}
	eff := EffectiveSchedule(time.Wednesday, 1, *day)
	if !eff.CoachOverride || eff.Title != "操场轻松快走 40m" || eff.Badge != "备考保精力" || eff.Note == "" {
		t.Fatalf("EffectiveSchedule mismatch: %+v", eff)
	}

	// Empty CoachDirective should normalize cleanly back to nil.
	st, err = Update(path, func(s *Store) error {
		s.Day("2026-12-09").Coach = &CoachDirective{Mode: CoachModeNormal}
		return nil
	})
	if err != nil {
		t.Fatalf("Clear coach via empty directive: %v", err)
	}
	if st.Day("2026-12-09").Coach != nil {
		t.Fatalf("expected empty CoachDirective to normalize to nil, got %+v", st.Day("2026-12-09").Coach)
	}
}

func TestConcurrentUpdateFlockMergeSafety(t *testing.T) {
	path := filepath.Join(t.TempDir(), "concurrent-journal.json")
	if err := NewDefault().Save(path); err != nil {
		t.Fatal(err)
	}

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		idx := i
		go func() {
			defer wg.Done()
			_, err := Update(path, func(s *Store) error {
				d := s.Day("2026-12-09")
				d.WaterMl += 100
				d.AddMeal("加餐", fmt.Sprintf("item-%d", idx), 50, 5, "12:00")
				if idx == 0 {
					d.Coach = &CoachDirective{
						WorkoutTitle: "并发写入课表",
						Mode:         CoachModeRecovery,
					}
				}
				return nil
			})
			if err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Update failed: %v", err)
	}

	final, err := Load(path)
	if err != nil {
		t.Fatalf("final Load failed: %v", err)
	}
	d := final.Day("2026-12-09")
	if d.WaterMl != workers*100 {
		t.Fatalf("WaterMl = %d, want %d (lost concurrent update!)", d.WaterMl, workers*100)
	}
	if len(d.Meals) != workers {
		t.Fatalf("Meals count = %d, want %d (lost concurrent meal!)", len(d.Meals), workers)
	}
	if d.Coach == nil || d.Coach.WorkoutTitle != "并发写入课表" {
		t.Fatalf("CoachDirective lost during concurrent writes: %+v", d.Coach)
	}
}

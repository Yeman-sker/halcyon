package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

func TestHalcyonV3InteractionsAndPersistence(t *testing.T) {
	tmpDir := t.TempDir()
	healthSample := `cindy-health	1
generated	2026-12-08 21:06:02 +0800
window_days	7
day	Steps	2026-12-07 10:00:00 +0800	2026-12-07 20:00:00 +0800	6289	count
day	Steps	2026-12-08 10:11:10 +0800	2026-12-08 20:59:53 +0800	8902	count
day	Walking + Running Distance	2026-12-08 10:11:10 +0800	2026-12-08 21:00:01 +0800	6.21	km
day	Active Calories	2026-12-08 10:11:10 +0800	2026-12-08 20:55:54 +0800	289	kcal
day	Flights Climbed	2026-12-08 19:23:11 +0800	2026-12-08 19:23:32 +0800	2	count
`
	if err := os.WriteFile(filepath.Join(tmpDir, "health-2026-12-08.txt"), []byte(healthSample), 0o600); err != nil {
		t.Fatal(err)
	}
	journalPath := filepath.Join(tmpDir, "halcyon-journal.json")
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.FixedZone("CST", 8*3600))

	app := newHalcyonApp(tmpDir, journalPath, now)
	tt := ui.NewTester(app.view, 1280, 800)
	tt.Advance(300 * time.Millisecond)

	if !tt.HasText("Halcyon") || !tt.HasText("8,902") {
		t.Fatalf("expected brand and synced step count in view; got texts: %q", tt.Texts())
	}

	// Click +250 ml hydration button and verify state + persistence.
	if err := tt.Click("+250 ml"); err != nil {
		t.Fatalf("click +250 ml: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if app.todayEntry().WaterMl != 250 {
		t.Fatalf("WaterMl = %d, want 250", app.todayEntry().WaterMl)
	}

	// Open Share Poster drawer via ⌘E and verify default privacy toggle + live bitmap.
	tt.Key(ui.Cmd, ui.KeyE)
	tt.Advance(300 * time.Millisecond)
	if !app.drawerOpen || app.lastDrawer != drawerShare || !app.shareHideWeight {
		t.Fatalf("expected drawerShare open with hideWeight=true, got open=%v id=%q hide=%v", app.drawerOpen, app.lastDrawer, app.shareHideWeight)
	}
	if app.sharePreviewBM == nil || len(app.sharePNG) == 0 {
		t.Fatalf("expected live share poster preview bitmap and PNG bytes")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if app.drawerOpen {
		t.Fatalf("expected Escape to close share drawer")
	}

	// Open slide-over drawer via "护小腿守则" and dismiss with Escape.
	if err := tt.Click("护小腿守则"); err != nil {
		t.Fatalf("click rules drawer: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !app.drawerOpen || app.lastDrawer != drawerRules {
		t.Fatalf("expected drawerRules open, got open=%v id=%q", app.drawerOpen, app.lastDrawer)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)
	if app.drawerOpen {
		t.Fatalf("expected Escape to close drawer")
	}

	// Trigger safety red-line via "刺痛" calf segment.
	if err := tt.Click("刺痛"); err != nil {
		t.Fatalf("click 刺痛: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("红线") {
		t.Fatalf("expected safety red-line pill '红线' when 刺痛 selected")
	}

	// Seed MealPlan + meal with 2 archived photos so Log page tests new album & dual cards.
	samplePhoto := filepath.Join(tmpDir, "src-meal.png")
	{
		img := image.NewRGBA(image.Rect(0, 0, 320, 240))
		for y := 0; y < 240; y++ {
			for x := 0; x < 320; x++ {
				img.SetRGBA(x, y, color.RGBA{R: 210, G: 175, B: 140, A: 255})
			}
		}
		f, err := os.Create(samplePhoto)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
	rel1, err := journal.ArchiveMealPhoto(journalPath, "2026-12-08", "m-photo-1", 1, samplePhoto)
	if err != nil {
		t.Fatal(err)
	}
	rel2, err := journal.ArchiveMealPhoto(journalPath, "2026-12-08", "m-photo-1", 2, samplePhoto)
	if err != nil {
		t.Fatal(err)
	}
	app.mutateAndPersist(func(st *journal.Store) {
		st.MealPlan = &journal.MealPlanHint{
			Headline: "今明清淡高蛋白",
			Meals: []journal.PlannedMeal{
				{Slot: "今晚", Title: "番茄虾仁老豆腐蛋锅", Detail: "少油快煮 · 补足蛋白"},
			},
			Groceries: []journal.GroceryItem{
				{Name: "巴沙鱼柳", Note: "明早盒马买", Bought: false},
			},
		}
		d := st.Day("2026-12-08")
		d.Meals = append(d.Meals, journal.MealEntry{
			ID:       "m-photo-1",
			Slot:     "午餐",
			Name:     "番茄虾仁豆腐锅",
			Calories: 460,
			ProteinG: 44,
			LoggedAt: "12:20",
			Photos:   []string{rel1, rel2},
			Note:     "优质蛋白非常稳，汤底清淡控油满分。",
		})
	})

	// Switch to 饮食 tab: verify hardcoded 6-tile presets are gone, MealPlan dual cards render,
	// grocery toggle persists, and clicking meal opens Meal Detail photo drawer.
	if err := tt.Click("饮食"); err != nil {
		t.Fatalf("click 饮食: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if app.page != pageLog {
		t.Fatalf("page = %q, want %q", app.page, pageLog)
	}
	if tt.HasText("纯黑咖啡") || tt.HasText("211 午餐") {
		t.Fatalf("expected hardcoded 6-tile presets removed from Log view")
	}
	if !tt.HasText("接下来吃什么") || !tt.HasText("备菜清单") || !tt.HasText("番茄虾仁老豆腐蛋锅") || !tt.HasText("巴沙鱼柳") {
		t.Fatalf("expected MealPlan dual cards in Log view; got texts: %q", tt.Texts())
	}

	// Toggle grocery checkbox and verify persisted state.
	if err := tt.Click("巴沙鱼柳"); err != nil {
		t.Fatalf("click grocery item: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if app.store.MealPlan == nil || !app.store.MealPlan.Groceries[0].Bought {
		t.Fatalf("expected grocery item toggled bought=true")
	}

	// Click meal row to open slide-over Meal Detail photo gallery drawer.
	if err := tt.Click("番茄虾仁豆腐锅"); err != nil {
		t.Fatalf("click meal row: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !app.drawerOpen || app.lastDrawer != drawerMealDetail || app.detailMealID != "m-photo-1" {
		t.Fatalf("expected drawerMealDetail open, got open=%v id=%q meal=%q", app.drawerOpen, app.lastDrawer, app.detailMealID)
	}
	if !tt.HasText("Cindy 简评") || !tt.HasText("1 / 2") {
		t.Fatalf("expected meal detail note and photo counter; texts=%q", tt.Texts())
	}
	if err := tt.Click("查看第 2 张照片"); err != nil {
		t.Fatalf("click second photo thumbnail: %v", err)
	}
	tt.Advance(150 * time.Millisecond)
	if app.detailPhotoIdx != 1 {
		t.Fatalf("detailPhotoIdx = %d, want 1", app.detailPhotoIdx)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Advance(300 * time.Millisecond)

	// Switch to 趋势 tab and expand 每日明细.
	if err := tt.Click("趋势"); err != nil {
		t.Fatalf("click 趋势: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("七日节律") {
		t.Fatalf("trends heading missing")
	}
	if err := tt.Click("每日明细"); err != nil {
		t.Fatalf("click 每日明细: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !app.detailsOpen {
		t.Fatalf("expected 每日明细 to expand")
	}

	// Switch to 冲刺 tab and verify 84.0 kg / 74–76 kg / 79 kg Phase-2 baseline.
	if err := tt.Click("冲刺"); err != nil {
		t.Fatalf("click 冲刺: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("六十日冲刺") || !tt.HasText("84.0") || !tt.HasText("74–76") || !tt.HasText("29.1") || !tt.HasText("79 kg 解锁二阶段") {
		t.Fatalf("sprint baseline mismatch; got texts: %q", tt.Texts())
	}

	// Verify atomic persisted JSON round-trips cleanly.
	reloaded, err := journal.Load(journalPath)
	if err != nil {
		t.Fatalf("reload persisted journal: %v", err)
	}
	got := reloaded.Day("2026-12-08")
	if got.WaterMl != 250 || got.TotalCalories() != 460 || got.LegStatus != journal.LegSharpPain {
		t.Fatalf("persisted day mismatch: %+v", got)
	}
	if reloaded.MealPlan == nil || !reloaded.MealPlan.Groceries[0].Bought {
		t.Fatalf("persisted MealPlan grocery toggle lost: %+v", reloaded.MealPlan)
	}
}

func TestHotReloadMidnightRolloverAndMergeSafety(t *testing.T) {
	tmpDir := t.TempDir()
	journalPath := filepath.Join(tmpDir, "halcyon-journal.json")
	loc := time.FixedZone("CST", 8*3600)
	day1 := time.Date(2026, 12, 8, 23, 50, 0, 0, loc)

	app := newHalcyonApp(tmpDir, journalPath, day1)
	if err := app.store.Save(journalPath); err != nil {
		t.Fatal(err)
	}
	app.recordJournalStamp()

	// No external change yet -> hasExternalChanges must be false.
	if d, j, h := app.hasExternalChanges(day1.Add(2 * time.Second)); d || j || h {
		t.Fatalf("expected no external changes, got day=%v journal=%v health=%v", d, j, h)
	}

	// Simulate Cindy externally writing a CoachDirective + meal via halcyonctl.
	_, err := journal.Update(journalPath, func(s *journal.Store) error {
		d := s.Day("2026-12-08")
		d.AddMeal("晚餐", "Cindy 推荐卤牛肉", 480, 46, "19:10")
		d.Coach = &journal.CoachDirective{
			WorkoutTitle:  "操场轻松快走 45m",
			WorkoutDetail: "小腿微紧 · 今晚降载保恢复",
			Note:          "走完拉伸比目鱼肌 2 组，23 点前入睡",
			Mode:          journal.CoachModeRecovery,
		}
		return nil
	})
	if err != nil {
		t.Fatalf("external Update: %v", err)
	}

	// User clicks +250 ml in GUI BEFORE hot-reload ticks -> must merge without clobbering Cindy's writes!
	app.addWater(250)
	merged := app.todayEntry()
	if merged.WaterMl != 250 || len(merged.Meals) != 1 || merged.Coach == nil || merged.Coach.WorkoutTitle != "操场轻松快走 45m" {
		t.Fatalf("GUI mutation clobbered external Cindy updates: %+v", merged)
	}

	// Render view and verify Cindy coach badge + workout title + note render cleanly.
	tt := ui.NewTester(app.view, 1280, 800)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("恢复降载") || !tt.HasText("操场轻松快走 45m") || !tt.HasText("走完拉伸比目鱼肌") {
		t.Fatalf("expected coach directive rendered in Today card; texts=%q", tt.Texts())
	}

	// Simulate another external write and verify hot-reload detects & applies it.
	_, err = journal.Update(journalPath, func(s *journal.Store) error {
		s.Day("2026-12-08").Coach.Mode = journal.CoachModeExamCare
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !app.syncExternalChanges(day1.Add(5 * time.Second)) {
		t.Fatalf("expected syncExternalChanges to detect external journal edit")
	}
	if app.todayEntry().Coach.BadgeLabel() != "备考保精力" {
		t.Fatalf("expected reloaded exam_care badge, got %+v", app.todayEntry().Coach)
	}

	// Simulate crossing midnight into 2026-12-09.
	day2 := time.Date(2026, 12, 9, 0, 1, 0, 0, loc)
	if !app.syncExternalChanges(day2) {
		t.Fatalf("expected midnight rollover to trigger syncExternalChanges")
	}
	if app.todayStr != "2026-12-09" {
		t.Fatalf("todayStr = %q, want 2026-12-09", app.todayStr)
	}
}

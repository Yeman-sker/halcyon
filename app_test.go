package main

import (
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

	// Switch to 饮食 tab and log a preset meal.
	if err := tt.Click("饮食"); err != nil {
		t.Fatalf("click 饮食: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	if app.page != pageLog {
		t.Fatalf("page = %q, want %q", app.page, pageLog)
	}
	if err := tt.Click("标准早餐"); err != nil {
		t.Fatalf("click 标准早餐: %v", err)
	}
	tt.Advance(250 * time.Millisecond)
	if app.todayEntry().TotalCalories() != 400 {
		t.Fatalf("TotalCalories = %d, want 400", app.todayEntry().TotalCalories())
	}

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
	if got.WaterMl != 250 || got.TotalCalories() != 400 || got.LegStatus != journal.LegSharpPain {
		t.Fatalf("persisted day mismatch: %+v", got)
	}
}

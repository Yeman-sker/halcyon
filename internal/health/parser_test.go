package health

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirMergesAndParsesSleep(t *testing.T) {
	dir := t.TempDir()

	older := `cindy-health	1
generated	2026-12-07 20:00:00 +0800
window_days	7
day	Steps	2026-11-30 08:00:00 +0800	2026-11-30 21:00:00 +0800	5120	count
day	Steps	2026-12-07 08:00:00 +0800	2026-12-07 20:00:00 +0800	6000	count
day	Active Calories	2026-12-07 08:00:00 +0800	2026-12-07 20:00:00 +0800	200.5	kcal
`
	newer := `cindy-health	1
generated	2026-12-08 21:06:02 +0800
window_days	7
day	Steps	2026-12-07 18:35:04 +0800	2026-12-07 20:50:38 +0800	6289	count
day	Steps	2026-12-08 10:11:10 +0800	2026-12-08 20:59:53 +0800	8902	count
day	Walking + Running Distance	2026-12-08 10:11:10 +0800	2026-12-08 21:00:01 +0800	6.2088	km
day	Active Calories	2026-12-08 10:11:10 +0800	2026-12-08 20:55:54 +0800	288.996	kcal
day	Flights Climbed	2026-12-08 19:23:11 +0800	2026-12-08 19:23:32 +0800	2	count
sample	Sleep	2026-12-07 23:30:00 +0800	2026-12-08 04:00:00 +0800	Core	
sample	Sleep	2026-12-08 04:00:00 +0800	2026-12-08 07:00:00 +0800	REM	
sample	Sleep	2026-12-08 07:00:00 +0800	2026-12-08 07:20:00 +0800	Awake	
`
	if err := os.WriteFile(filepath.Join(dir, "health-2026-12-07.txt"), []byte(older), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "health-2026-12-08.txt"), []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}

	snap, err := LoadDir(dir)
	if err != nil {
		t.Fatalf("LoadDir failed: %v", err)
	}
	if snap.FileCount != 2 {
		t.Fatalf("FileCount = %d, want 2", snap.FileCount)
	}
	if snap.LatestFile != "health-2026-12-08.txt" {
		t.Fatalf("LatestFile = %q, want health-2026-12-08.txt", snap.LatestFile)
	}
	if len(snap.Days) != 3 {
		t.Fatalf("len(Days) = %d, want 3", len(snap.Days))
	}
	if snap.Days[0].Date != "2026-11-30" || snap.Days[0].Steps != 5120 {
		t.Errorf("older day not preserved: %+v", snap.Days[0])
	}
	if snap.Days[1].Date != "2026-12-07" || snap.Days[1].Steps != 6289 {
		t.Errorf("newer snapshot did not override 2026-12-07 steps: %+v", snap.Days[1])
	}
	if !snap.Days[1].HasActiveCal || snap.Days[1].ActiveCalories != 200.5 {
		t.Errorf("existing metric on 2026-12-07 was lost: %+v", snap.Days[1])
	}
	latest := snap.Days[2]
	if latest.Date != "2026-12-08" || latest.Steps != 8902 || latest.FlightsClimbed != 2 {
		t.Errorf("latest day mismatch: %+v", latest)
	}
	if !latest.HasSleep || latest.SleepHours != 7.5 {
		t.Errorf("SleepHours = %.2f (has=%v), want 7.5", latest.SleepHours, latest.HasSleep)
	}
}

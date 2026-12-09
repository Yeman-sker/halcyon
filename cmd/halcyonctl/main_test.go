package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHalcyonctlEndToEndAllSubcommands(t *testing.T) {
	tmp := t.TempDir()
	syncDir := filepath.Join(tmp, "HealthSync")
	if err := os.MkdirAll(syncDir, 0o755); err != nil {
		t.Fatal(err)
	}
	healthData := `cindy-health	1
generated	2026-12-09 09:15:00 +0800
window_days	7
day	Steps	2026-12-08 08:00:00 +0800	2026-12-08 21:00:00 +0800	11818	count
day	Steps	2026-12-09 08:00:00 +0800	2026-12-09 09:10:00 +0800	4520	count
day	Walking + Running Distance	2026-12-09 08:00:00 +0800	2026-12-09 09:10:00 +0800	3.15	km
day	Active Calories	2026-12-09 08:00:00 +0800	2026-12-09 09:10:00 +0800	210	kcal
day	Flights Climbed	2026-12-09 08:00:00 +0800	2026-12-09 09:10:00 +0800	12	count
`
	if err := os.WriteFile(filepath.Join(syncDir, "health-2026-12-09.txt"), []byte(healthData), 0o600); err != nil {
		t.Fatal(err)
	}
	journalPath := filepath.Join(syncDir, "halcyon-journal.json")
	fixedNow := func() time.Time {
		return time.Date(2026, 12, 9, 10, 30, 0, 0, time.FixedZone("CST", 8*3600))
	}

	execCLI := func(args ...string) (int, string, string) {
		base := []string{"--journal", journalPath, "--sync-dir", syncDir, "--date", "2026-12-09"}
		var out, errBuf bytes.Buffer
		code := run(append(base, args...), &out, &errBuf, fixedNow)
		return code, out.String(), errBuf.String()
	}

	// 1. meal add (with --photo & --note), meal photo --add, list, remove
	srcImgPath := filepath.Join(tmp, "lunch.png")
	{
		im := image.NewRGBA(image.Rect(0, 0, 1600, 1200))
		for y := 0; y < 1200; y++ {
			for x := 0; x < 1600; x++ {
				im.SetRGBA(x, y, color.RGBA{R: 225, G: 190, B: 155, A: 255})
			}
		}
		f, err := os.Create(srcImgPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, im); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}

	code, out, errOut := execCLI("meal", "add", "--slot", "早餐", "--name", "水煮蛋+豆浆", "--cal", "400", "--protein", "24", "--time", "08:15", "--photo", srcImgPath, "--note", "蛋白充足", "--json")
	if code != 0 {
		t.Fatalf("meal add failed (%d): %s %s", code, out, errOut)
	}
	var addResp struct {
		OK    bool `json:"ok"`
		Added struct {
			ID     string   `json:"id"`
			Photos []string `json:"photos"`
			Note   string   `json:"note"`
		} `json:"added"`
		TotalCalories int `json:"totalCalories"`
	}
	if err := json.Unmarshal([]byte(out), &addResp); err != nil || !addResp.OK || addResp.Added.ID == "" || addResp.TotalCalories != 400 {
		t.Fatalf("unexpected meal add json: %s (err=%v)", out, err)
	}
	if len(addResp.Added.Photos) != 1 || !strings.HasPrefix(addResp.Added.Photos[0], "meal-photos/2026-12-09/") || addResp.Added.Note != "蛋白充足" {
		t.Fatalf("meal photo/note archive mismatch: %+v", addResp.Added)
	}

	code, out, _ = execCLI("meal", "add", "--slot", "午餐", "--name", "211 鸡腿餐", "--cal", "580", "--protein", "44", "--json")
	if code != 0 {
		t.Fatalf("second meal add unexpected (%d): %s", code, out)
	}
	var addResp2 struct {
		Added struct {
			ID string `json:"id"`
		} `json:"added"`
	}
	_ = json.Unmarshal([]byte(out), &addResp2)

	// Append 2 photos + note via `meal photo`
	code, out, errOut = execCLI("meal", "photo", "--id", addResp2.Added.ID, "--add", srcImgPath, "--add", srcImgPath, "--note", "去皮鸡腿控油很稳", "--json")
	if code != 0 || !strings.Contains(out, "去皮鸡腿控油很稳") {
		t.Fatalf("meal photo failed (%d): %s %s", code, out, errOut)
	}

	code, out, _ = execCLI("meal", "list")
	if code != 0 || !strings.Contains(out, "水煮蛋+豆浆") || !strings.Contains(out, "211 鸡腿餐") || !strings.Contains(out, "2图") {
		t.Fatalf("meal list unexpected (%d): %s", code, out)
	}
	code, _, errOut = execCLI("meal", "remove", "--id", addResp.Added.ID, "--json")
	if code != 0 {
		t.Fatalf("meal remove failed (%d): %s", code, errOut)
	}

	// 1b. mealplan set / show / clear
	code, out, errOut = execCLI("mealplan", "set",
		"--headline", "今明高蛋白备菜",
		"--meal", "今晚|番茄虾仁老豆腐蛋锅|少油快煮，汤清不腻",
		"--meal", "明早|水煮蛋 + 无糖豆浆|顺手补半根玉米",
		"--grocery", "巴沙鱼柳|明早盒马买，当天清",
		"--bought", "老豆腐与鸡蛋|宿舍冰箱已备",
		"--footnote", "轻提示 · 到点再和 Cindy 微调",
		"--json")
	if code != 0 || !strings.Contains(out, "番茄虾仁老豆腐蛋锅") || !strings.Contains(out, `"bought": true`) {
		t.Fatalf("mealplan set failed (%d): %s %s", code, out, errOut)
	}
	if code, out, errOut = execCLI("mealplan", "show"); code != 0 || !strings.Contains(out, "[x] 老豆腐与鸡蛋") {
		t.Fatalf("mealplan show failed (%d): %s %s", code, out, errOut)
	}

	// 2. water add & set (including negative delta)
	if code, _, errOut = execCLI("water", "add", "500"); code != 0 {
		t.Fatalf("water add failed: %s", errOut)
	}
	if code, _, errOut = execCLI("water", "add", "-100"); code != 0 {
		t.Fatalf("water negative add failed: %s", errOut)
	}
	if code, out, errOut = execCLI("water", "set", "1750", "--json"); code != 0 || !strings.Contains(out, `"waterMl": 1750`) {
		t.Fatalf("water set failed (%d): %s %s", code, out, errOut)
	}

	// 3. workout set (partial flag updates must preserve unset flags)
	if code, _, errOut = execCLI("workout", "set", "--cardio=true", "--squats=true"); code != 0 {
		t.Fatalf("workout set 1 failed: %s", errOut)
	}
	if code, out, errOut = execCLI("workout", "set", "--stretch=true", "--pushups=true", "--plank=true", "--json"); code != 0 {
		t.Fatalf("workout set 2 failed: %s", errOut)
	}
	if !strings.Contains(out, `"cardioDone": true`) || !strings.Contains(out, `"stretchDone": true`) || !strings.Contains(out, `"squats": true`) {
		t.Fatalf("partial workout update clobbered prior flags: %s", out)
	}

	// 4. body set (partial updates + safety alert)
	if code, _, errOut = execCLI("body", "set", "--leg", "mild_soreness", "--sleep", "7.5", "--notes", "小腿微紧但可快走"); code != 0 {
		t.Fatalf("body set 1 failed: %s", errOut)
	}
	if code, out, errOut = execCLI("body", "set", "--hypoglycemia=false", "--json"); code != 0 {
		t.Fatalf("body set 2 failed: %s", errOut)
	}
	if !strings.Contains(out, `"legStatus": "mild_soreness"`) || !strings.Contains(out, `"sleepHours": 7.5`) {
		t.Fatalf("partial body set clobbered prior fields: %s", out)
	}

	// 5. checkin add
	if code, out, errOut = execCLI("checkin", "add", "--weight", "83.2", "--waist", "91.5", "--note", "第二日空腹", "--json"); code != 0 {
		t.Fatalf("checkin add failed (%d): %s %s", code, out, errOut)
	}
	if !strings.Contains(out, `"weightKg": 83.2`) || !strings.Contains(out, `"waistCm": 91.5`) {
		t.Fatalf("unexpected checkin output: %s", out)
	}

	// 6. coach set (partial merge) & status --json
	if code, _, errOut = execCLI("coach", "set", "--workout", "操场快走 45m", "--detail", "备考日控心率 · 穿缓震鞋", "--mode", "exam_care"); code != 0 {
		t.Fatalf("coach set 1 failed: %s", errOut)
	}
	if code, _, errOut = execCLI("coach", "set", "--note", "考完再拉伸小腿，今晚睡满 7.5h"); code != 0 {
		t.Fatalf("coach set 2 failed: %s", errOut)
	}

	code, out, errOut = execCLI("status", "--json")
	if code != 0 {
		t.Fatalf("status --json failed (%d): %s", code, errOut)
	}
	var st statusPayload
	if err := json.Unmarshal([]byte(out), &st); err != nil {
		t.Fatalf("unmarshal status json: %v\n%s", err, out)
	}
	if st.Health.Steps != 4520 || st.Nutrition.Calories != 580 || st.Water.WaterMl != 1750 {
		t.Fatalf("status telemetry mismatch: %+v", st)
	}
	if !st.Workout.CoachOverride || st.Workout.EffectiveTitle != "操场快走 45m" || st.Workout.CoachBadge != "备考保精力" || st.Workout.CoachNote != "考完再拉伸小腿，今晚睡满 7.5h" {
		t.Fatalf("status coach fields mismatch: %+v", st.Workout)
	}
	if st.Sprint.CurrentWeightKg != 83.2 || st.Sprint.Phase2ThresholdKg != 79.0 || st.Sprint.ToPhase2Kg != 4.2 {
		t.Fatalf("status sprint mismatch: %+v", st.Sprint)
	}
	if st.MealPlan == nil || len(st.MealPlan.Meals) != 2 || len(st.MealPlan.Groceries) != 2 {
		t.Fatalf("status missing mealPlan: %+v", st.MealPlan)
	}
	if len(st.Nutrition.Meals) != 1 || len(st.Nutrition.Meals[0].Photos) != 2 || st.Nutrition.Meals[0].Note != "去皮鸡腿控油很稳" {
		t.Fatalf("status missing meal photos/note: %+v", st.Nutrition.Meals)
	}

	// Verify mealplan clear
	if code, _, errOut = execCLI("mealplan", "clear"); code != 0 {
		t.Fatalf("mealplan clear failed: %s", errOut)
	}
	if code, out, _ = execCLI("mealplan", "show", "--json"); code != 0 || !strings.Contains(out, `"mealPlan": null`) {
		t.Fatalf("expected cleared mealPlan, got: %s", out)
	}

	// Human readable status also succeeds
	if code, out, errOut = execCLI("status"); code != 0 || !strings.Contains(out, "备考保精力") || !strings.Contains(out, "Cindy 叮嘱") {
		t.Fatalf("human status unexpected (%d): %s %s", code, out, errOut)
	}

	// 7. poster export via CLI (1200x1600 PNG)
	posterOut := filepath.Join(tmp, "cli-poster.png")
	code, out, errOut = execCLI("poster", "--hide-weight=false", "--out", posterOut, "--json")
	if code != 0 {
		t.Fatalf("poster export failed (%d): %s %s", code, out, errOut)
	}
	rawPNG, err := os.ReadFile(posterOut)
	if err != nil {
		t.Fatalf("read exported poster: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(rawPNG))
	if err != nil || img.Bounds().Dx() != 1200 || img.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected CLI poster PNG: bounds=%v err=%v", img.Bounds(), err)
	}

	// 8. coach clear restores default schedule
	if code, _, errOut = execCLI("coach", "clear"); code != 0 {
		t.Fatalf("coach clear failed: %s", errOut)
	}
	code, out, _ = execCLI("status", "--json")
	if err := json.Unmarshal([]byte(out), &st); err != nil || st.Workout.CoachOverride {
		t.Fatalf("expected coach cleared, got %+v", st.Workout)
	}
}

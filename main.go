package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

func main() {
	syncDirFlag := flag.String("sync-dir", "", "Apple Health HealthSync directory")
	journalFlag := flag.String("journal", "", "Path to halcyon-journal.json")
	verifyShots := flag.String("verify-shots", "", "Capture GPU-rendered screenshots of all 6 v3 states to this directory and exit")
	flag.Parse()

	now := time.Now()
	journalPath := *journalFlag
	if *verifyShots != "" && journalPath == "" {
		journalPath = filepath.Join(*verifyShots, "_verify-journal.json")
	}

	app := newHalcyonApp(*syncDirFlag, journalPath, now)

	mygo.Theme.SetSource(mygo.ThemeLight)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mygo.App.WhenReady(func() {
		stateKey := "halcyon-v3-main"
		if *verifyShots != "" {
			stateKey = ""
		}
		app.win = mygo.NewWindow(mygo.WindowOptions{
			Title:           "Halcyon",
			Width:           1280,
			Height:          800,
			MinWidth:        1080,
			MinHeight:       720,
			StateKey:        stateKey,
			BackgroundColor: "#F2EFE9",
			TitleBarStyle:   mygo.TitleBarHiddenInset,
			TitleBarHeight:  48,
			Content:         ui.View(app.view),
		})

		app.win.OnClosed(func() {
			cancel()
		})

		if *verifyShots != "" {
			go runVerifyCapture(app, *verifyShots)
		} else {
			app.startWatch(ctx)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func runVerifyCapture(app *halcyonApp, outDir string) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatalf("mkdir verify shots: %v", err)
	}
	// Let Metal shaders compile and initial frame settle cleanly.
	time.Sleep(1100 * time.Millisecond)

	applyAndCapture := func(name string, mutate func()) {
		done := make(chan struct{})
		app.win.Update(func() {
			mutate()
			close(done)
		})
		<-done
		// Allow spring & crossfade animations and Retina SVG atlas uploads to settle cleanly.
		time.Sleep(850 * time.Millisecond)
		png, err := app.win.CapturePage()
		if err != nil {
			log.Fatalf("capture %s: %v", name, err)
		}
		dst := filepath.Join(outDir, name+".png")
		if err := os.WriteFile(dst, png, 0o644); err != nil {
			log.Fatalf("write %s: %v", name, err)
		}
		fmt.Printf("captured %s (%d bytes)\n", dst, len(png))
	}

	// Seed clean isolated sandbox state matching v3 screenshots.
	applyAndCapture("01-today", func() {
		app.mutateAndPersist(func(st *journal.Store) {
			d := st.Day(app.todayStr)
			d.WaterMl = 1750
			d.SleepHours = 7.5
			d.Strength.Squats = true
			d.Strength.Pushups = true
			d.Strength.Plank = true
			if len(d.Meals) == 0 {
				d.AddMeal("早餐", "标准早餐", 400, 22, "08:15")
				d.AddMeal("午餐", "211 午餐", 600, 42, "12:20")
			}
		})
		app.switchPage(pageToday)
	})

	// 1b. Today with Cindy dynamic CoachDirective (exam_care badge + note).
	applyAndCapture("01b-today-coach", func() {
		d := app.todayEntry()
		d.Coach = &journal.CoachDirective{
			WorkoutTitle:  "操场轻松快走 45m",
			WorkoutDetail: "备考日控心率 125 · 全脚掌轻落 · 穿缓震鞋",
			Note:          "今晚 23:00 前入睡保精力，晚饭补足优质蛋白与半拳慢碳。",
			Mode:          journal.CoachModeExamCare,
			UpdatedAt:     app.today.Format(time.RFC3339),
		}
	})

	// Clear coach directive before capturing standard drawers & redline views.
	app.win.Update(func() {
		app.todayEntry().Coach = nil
	})

	// 2. Slide-over frosted Share Poster drawer open on Today (live WYSIWYG preview).
	applyAndCapture("02-today-share-drawer", func() {
		d := app.todayEntry()
		d.CardioDone = true
		d.StretchDone = true
		app.openShareDrawer()
	})

	// Export real 1200×1600 Share Poster PNGs (privacy ON default + with weight).
	exportPoster := func(filename string, hideWeight bool) {
		done := make(chan struct{})
		var pngBytes []byte
		app.win.Update(func() {
			app.shareHideWeight = hideWeight
			app.ensureSharePreview()
			pngBytes = append([]byte(nil), app.sharePNG...)
			close(done)
		})
		<-done
		dst := filepath.Join(outDir, filename)
		if err := os.WriteFile(dst, pngBytes, 0o644); err != nil {
			log.Fatalf("write poster %s: %v", filename, err)
		}
		fmt.Printf("exported poster %s (%d bytes)\n", dst, len(pngBytes))
	}
	exportPoster(fmt.Sprintf("Halcyon-%s.png", app.todayStr), true)
	exportPoster(fmt.Sprintf("Halcyon-%s-with-weight.png", app.todayStr), false)

	// 3. Today safety red-line state (low sleep + sharp pain triggers coral strip & pill).
	applyAndCapture("03-today-redline", func() {
		app.closeDrawer()
		d := app.todayEntry()
		d.SleepHours = 6.5
		d.LegStatus = "sharp_pain"
	})

	// 4. Trends screen (clear redline back to calm state).
	applyAndCapture("04-trends", func() {
		d := app.todayEntry()
		d.SleepHours = 7.5
		d.LegStatus = "normal"
		app.switchPage(pageTrends)
	})

	// 5. Log (Nourish) screen.
	applyAndCapture("05-log", func() {
		app.switchPage(pageLog)
	})

	// 6. Sprint screen.
	applyAndCapture("06-sprint", func() {
		app.switchPage(pageSprint)
	})

	// 7. Export 2x Retina animated Kubai icon multi-keyframe verification sheet.
	if kfPNG, err := renderAnimKeyframeSheetPNG(); err == nil {
		kfPath := filepath.Join(outDir, "08-animated-icons-keyframes.png")
		if err := os.WriteFile(kfPath, kfPNG, 0o644); err != nil {
			log.Fatalf("write keyframe sheet: %v", err)
		}
		fmt.Printf("exported keyframes %s (%d bytes)\n", kfPath, len(kfPNG))
	} else {
		log.Fatalf("render keyframe sheet: %v", err)
	}

	_ = os.Remove(app.journalPath)
	app.win.Close()
}

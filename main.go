package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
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

	// Seed isolated sandbox photos (including an EXIF Orientation=6 iPhone-style portrait JPEG)
	// inside outDir — never touches the user's real HealthSync directory.
	breakfastPhotoRel, lunchPhoto1Rel, lunchPhoto2Rel := seedVerifyMealPhotos(app.journalPath, outDir, app.todayStr)

	// Seed clean isolated sandbox state matching v3 screenshots + Cindy MealPlan & real photos.
	var lunchMealID string
	applyAndCapture("01-today", func() {
		app.mutateAndPersist(func(st *journal.Store) {
			d := st.Day(app.todayStr)
			d.WaterMl = 1750
			d.SleepHours = 7.5
			d.Strength.Squats = true
			d.Strength.Pushups = true
			d.Strength.Plank = true
			if len(d.Meals) == 0 {
				d.AddMeal("早餐", "燕麦蛋杯与温热美式", 410, 24, "08:15")
				d.Meals[len(d.Meals)-1].Photos = []string{breakfastPhotoRel}
				d.Meals[len(d.Meals)-1].Note = "慢碳配鸡蛋稳住了上午血糖，蛋白质达标。"

				m2 := d.AddMeal("午餐", "番茄虾仁老豆腐蛋锅", 560, 44, "12:20")
				d.Meals[len(d.Meals)-1].Photos = []string{lunchPhoto1Rel, lunchPhoto2Rel}
				d.Meals[len(d.Meals)-1].Note = "汤底清亮无多余浮油，虾仁和老豆腐蛋白密度很高，饱腹感能稳撑到傍晚。"
				lunchMealID = m2.ID
			} else if len(d.Meals) >= 2 {
				lunchMealID = d.Meals[1].ID
			}
			st.MealPlan = &journal.MealPlanHint{
				Meals: []journal.PlannedMeal{
					{Slot: "今晚", Title: "巴沙鱼时蔬嫩豆腐锅", Detail: "少油清炖 · 鱼柳 180g + 半拳糙米"},
					{Slot: "明早", Title: "水煮双蛋 + 无糖豆浆 + 玉米半根", Detail: "出门前 10 分钟搞定，蛋白 24g"},
					{Slot: "明晚", Title: "清炒嫩牛肉卷配西蓝花", Detail: "配一碗冬瓜海带汤，控盐护水肿"},
				},
				Groceries: []journal.GroceryItem{
					{Name: "嫩牛肉卷 / 巴沙鱼柳", Note: "明早盒马下单，当天清", Bought: false},
					{Name: "老豆腐 + 番茄 3 个", Note: "备两顿汤锅用", Bought: true},
					{Name: "西蓝花 + 无糖豆浆", Note: "顺手补一盒小番茄", Bought: false},
				},
				Footnote:  journal.DefaultMealPlanFootnote,
				UpdatedAt: app.today.Format(time.RFC3339),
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

	// 5. Log (Nourish) screen: Cindy upcoming meal & grocery dual cards + photo album rows.
	applyAndCapture("05-log", func() {
		app.switchPage(pageLog)
	})

	// 5b. Slide-over Meal Photo Detail drawer (EXIF-corrected portrait hero + multi-photo switcher + Cindy note).
	applyAndCapture("05b-log-meal-detail", func() {
		app.openMealDetail(lunchMealID)
	})

	// 6. Sprint screen.
	applyAndCapture("06-sprint", func() {
		app.closeDrawer()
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
	_ = os.Remove(app.journalPath + ".lock")
	_ = os.RemoveAll(filepath.Join(outDir, "meal-photos"))
	app.win.Close()
}

// seedVerifyMealPhotos synthesizes appetizing studio-plated food photos inside outDir
// (including a JPEG encoded with APP1 EXIF Orientation=6 to verify upright portrait rotation)
// and archives them through the real journal.ArchiveMealPhoto pipeline.
func seedVerifyMealPhotos(journalPath, outDir, dateStr string) (breakfastRel, lunchPortraitRel, lunchOverheadRel string) {
	tmpDir := filepath.Join(outDir, "_tmp_seed_photos")
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		log.Fatalf("mkdir seed photos: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// 1. Portrait 3:4 plated tomato-shrimp-tofu dish, intentionally stored rotated 90° CCW
	//    with APP1 EXIF Orientation=6 so ArchiveMealPhoto must rotate it 90° CW back to upright 3:4!
	portraitUpright := drawPlatedDishPhoto(900, 1200, "lunch-portrait")
	storedCCW := rotate90CCWForExif6(portraitUpright)
	portraitSrc := filepath.Join(tmpDir, "lunch-exif6.jpg")
	if err := writeJPEGWithExifOrientation(portraitSrc, storedCCW, 6); err != nil {
		log.Fatalf("write exif6 seed photo: %v", err)
	}

	// 2. Landscape 4:3 overhead shot of the same dish (secondary gallery photo).
	overheadImg := drawPlatedDishPhoto(1200, 900, "lunch-overhead")
	overheadSrc := filepath.Join(tmpDir, "lunch-overhead.jpg")
	if err := writeJPEGWithExifOrientation(overheadSrc, overheadImg, 1); err != nil {
		log.Fatalf("write overhead seed photo: %v", err)
	}

	// 3. Square-ish breakfast cup & oats photo.
	breakfastImg := drawPlatedDishPhoto(1000, 1000, "breakfast")
	breakfastSrc := filepath.Join(tmpDir, "breakfast.jpg")
	if err := writeJPEGWithExifOrientation(breakfastSrc, breakfastImg, 1); err != nil {
		log.Fatalf("write breakfast seed photo: %v", err)
	}

	var err error
	breakfastRel, err = journal.ArchiveMealPhoto(journalPath, dateStr, "verify-m1", 1, breakfastSrc)
	if err != nil {
		log.Fatalf("archive breakfast photo: %v", err)
	}
	lunchPortraitRel, err = journal.ArchiveMealPhoto(journalPath, dateStr, "verify-m2", 1, portraitSrc)
	if err != nil {
		log.Fatalf("archive lunch portrait photo: %v", err)
	}
	lunchOverheadRel, err = journal.ArchiveMealPhoto(journalPath, dateStr, "verify-m2", 2, overheadSrc)
	if err != nil {
		log.Fatalf("archive lunch overhead photo: %v", err)
	}
	return breakfastRel, lunchPortraitRel, lunchOverheadRel
}

func drawPlatedDishPhoto(w, h int, kind string) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	fw, fh := float64(w), float64(h)
	cx, cy := fw*0.5, fh*0.54
	if kind == "lunch-overhead" {
		cy = fh * 0.50
	}

	// Warm linen table backdrop with soft directional window light from top-left.
	for y := 0; y < h; y++ {
		ny := float64(y) / fh
		for x := 0; x < w; x++ {
			nx := float64(x) / fw
			// Subtle linen gradient + warm shadow toward bottom-right
			light := 1.0 - 0.12*nx - 0.14*ny
			r := clampByte(234*light + 6*(1-ny))
			g := clampByte(228*light + 4*(1-ny))
			b := clampByte(218*light)
			// Soft top wooden mat band on portrait shot so upright orientation is visually unmistakable
			if kind == "lunch-portrait" && ny < 0.18 {
				r = clampByte(216 - 12*nx)
				g = clampByte(205 - 10*nx)
				b = clampByte(191 - 8*nx)
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: 255})
		}
	}

	drawSoftCircle := func(px, py, rad float64, c color.NRGBA, feather float64) {
		x0 := max(0, int(px-rad-feather))
		x1 := min(w-1, int(px+rad+feather))
		y0 := max(0, int(py-rad-feather))
		y1 := min(h-1, int(py+rad+feather))
		for y := y0; y <= y1; y++ {
			dy := float64(y) - py
			for x := x0; x <= x1; x++ {
				dx := float64(x) - px
				dist := math.Hypot(dx, dy)
				if dist > rad+feather {
					continue
				}
				alpha := float64(c.A) / 255.0
				if dist > rad {
					t := 1.0 - (dist-rad)/feather
					alpha *= t * t * (3 - 2*t)
				}
				dst := img.NRGBAAt(x, y)
				inv := 1.0 - alpha
				img.SetNRGBA(x, y, color.NRGBA{
					R: clampByte(float64(dst.R)*inv + float64(c.R)*alpha),
					G: clampByte(float64(dst.G)*inv + float64(c.G)*alpha),
					B: clampByte(float64(dst.B)*inv + float64(c.B)*alpha),
					A: 255,
				})
			}
		}
	}

	minDim := math.Min(fw, fh)
	bowlR := minDim * 0.36
	// Cast shadow under ceramic bowl
	drawSoftCircle(cx+minDim*0.03, cy+minDim*0.04, bowlR*1.02, color.NRGBA{R: 138, G: 126, B: 112, A: 72}, minDim*0.08)
	// Matte ivory ceramic bowl rim
	drawSoftCircle(cx, cy, bowlR, color.NRGBA{R: 247, G: 245, B: 240, A: 255}, 4)
	drawSoftCircle(cx, cy, bowlR*0.92, color.NRGBA{R: 232, G: 229, B: 222, A: 255}, 8)

	switch kind {
	case "breakfast":
		// Creamy oats + poached egg + iced americano glass above
		drawSoftCircle(cx, cy, bowlR*0.84, color.NRGBA{R: 237, G: 225, B: 204, A: 255}, 6)
		// Soft boiled egg whites & warm golden yolks
		drawSoftCircle(cx-bowlR*0.24, cy-bowlR*0.10, bowlR*0.26, color.NRGBA{R: 252, G: 250, B: 245, A: 255}, 4)
		drawSoftCircle(cx-bowlR*0.24, cy-bowlR*0.10, bowlR*0.14, color.NRGBA{R: 234, G: 171, B: 68, A: 255}, 3)
		drawSoftCircle(cx+bowlR*0.24, cy+bowlR*0.12, bowlR*0.25, color.NRGBA{R: 252, G: 250, B: 245, A: 255}, 4)
		drawSoftCircle(cx+bowlR*0.24, cy+bowlR*0.12, bowlR*0.13, color.NRGBA{R: 231, G: 164, B: 62, A: 255}, 3)
		// Blueberries / oats accents
		for _, pt := range [][2]float64{{-0.05, 0.36}, {0.14, -0.34}, {0.32, -0.22}} {
			drawSoftCircle(cx+bowlR*pt[0], cy+bowlR*pt[1], bowlR*0.075, color.NRGBA{R: 72, G: 84, B: 118, A: 255}, 2)
		}
	default:
		// Rich tomato broth base
		drawSoftCircle(cx, cy, bowlR*0.84, color.NRGBA{R: 214, G: 112, B: 82, A: 255}, 8)
		drawSoftCircle(cx-bowlR*0.08, cy-bowlR*0.10, bowlR*0.72, color.NRGBA{R: 226, G: 132, B: 96, A: 140}, 28)
		// Soft golden tofu cubes (approximated with warm rounded tiles)
		for _, pt := range [][2]float64{{-0.32, -0.22}, {-0.08, -0.34}, {0.22, -0.26}, {-0.28, 0.18}, {0.14, 0.28}} {
			drawSoftCircle(cx+bowlR*pt[0], cy+bowlR*pt[1], bowlR*0.14, color.NRGBA{R: 247, G: 238, B: 216, A: 255}, 4)
		}
		// Coral-pink poached shrimp arcs
		for _, pt := range [][2]float64{{0.04, -0.02}, {0.30, 0.04}, {-0.14, 0.34}, {0.28, -0.06}} {
			drawSoftCircle(cx+bowlR*pt[0], cy+bowlR*pt[1], bowlR*0.13, color.NRGBA{R: 236, G: 146, B: 114, A: 255}, 3)
			drawSoftCircle(cx+bowlR*pt[0]+bowlR*0.03, cy+bowlR*pt[1]-bowlR*0.02, bowlR*0.06, color.NRGBA{R: 249, G: 204, B: 184, A: 220}, 3)
		}
		// Fresh chive / greens dots on top
		for _, pt := range [][2]float64{{-0.04, -0.14}, {0.10, 0.10}, {-0.18, 0.02}, {0.06, -0.24}, {0.20, 0.16}} {
			drawSoftCircle(cx+bowlR*pt[0], cy+bowlR*pt[1], bowlR*0.045, color.NRGBA{R: 118, G: 146, B: 102, A: 235}, 2)
		}
		// On portrait shot, add a frosted glacier-blue water glass in the upper right corner
		if kind == "lunch-portrait" {
			gx, gy, gr := fw*0.77, fh*0.16, minDim*0.115
			drawSoftCircle(gx+10, gy+12, gr, color.NRGBA{R: 138, G: 144, B: 158, A: 55}, 18)
			drawSoftCircle(gx, gy, gr, color.NRGBA{R: 214, G: 228, B: 247, A: 240}, 3)
			drawSoftCircle(gx, gy, gr*0.80, color.NRGBA{R: 162, G: 192, B: 234, A: 225}, 6)
			drawSoftCircle(gx-gr*0.22, gy-gr*0.22, gr*0.24, color.NRGBA{R: 255, G: 255, B: 255, A: 140}, 8)
		}
	}
	return img
}

func rotate90CCWForExif6(src *image.NRGBA) *image.NRGBA {
	sb := src.Bounds()
	w, h := sb.Dx(), sb.Dy()
	// Inverse of 90° CW: new width = h, new height = w; dst(y, w-1-x) = src(x, y)
	dst := image.NewNRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.SetNRGBA(y, w-1-x, src.NRGBAAt(x, y))
		}
	}
	return dst
}

func writeJPEGWithExifOrientation(path string, img image.Image, orient uint16) error {
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 90}); err != nil {
		return err
	}
	data := raw.Bytes()
	if orient <= 1 {
		return os.WriteFile(path, data, 0o644)
	}
	// Inject minimal APP1 Exif header with Orientation tag after SOI (0xFF 0xD8).
	var tiff bytes.Buffer
	tiff.Write([]byte{'M', 'M'})
	_ = binary.Write(&tiff, binary.BigEndian, uint16(42))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(1))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(3))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(&tiff, binary.BigEndian, orient)
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0))
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0))

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	var out bytes.Buffer
	out.Write(data[:2])
	out.Write([]byte{0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(payload)+2))
	out.Write(payload)
	out.Write(data[2:])
	return os.WriteFile(path, out.Bytes(), 0o644)
}

func clampByte(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}

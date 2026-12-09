package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"halcyon/internal/health"
	"halcyon/internal/journal"
)

type healthDirStamp struct {
	count      int
	maxModNano int64
	totalSize  int64
}

func statHealthDir(dir string) healthDirStamp {
	if dir == "" {
		return healthDirStamp{}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return healthDirStamp{}
	}
	var st healthDirStamp
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasPrefix(name, "health-") || !strings.HasSuffix(name, ".txt") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		st.count++
		st.totalSize += info.Size()
		if mt := info.ModTime().UnixNano(); mt > st.maxModNano {
			st.maxModNano = mt
		}
	}
	return st
}

type pageID string

const (
	pageToday  pageID = "today"
	pageTrends pageID = "trends"
	pageLog    pageID = "log"
	pageSprint pageID = "sprint"
)

type drawerID string

const (
	drawerNone        drawerID = ""
	drawerMeals       drawerID = "meals"
	drawerRules       drawerID = "rules"
	drawerBody        drawerID = "body"
	drawerCustomMeal  drawerID = "customMeal"
	drawerDietRules   drawerID = "dietRules"
	drawerWeightEntry drawerID = "weightEntry"
	drawerStageRules  drawerID = "stageRules"
	drawerShare       drawerID = "share"
	drawerMealDetail  drawerID = "mealDetail"
)

var pageOrder = []pageID{pageToday, pageTrends, pageLog, pageSprint}
var pageLabels = []string{"今日", "趋势", "饮食", "冲刺"}
var pageIcons = []string{"sun", "chart-column-increasing", "utensils", "hourglass"}

type halcyonApp struct {
	win *mygo.Window

	syncDir     string
	journalPath string
	today       time.Time
	todayStr    string

	healthSnap health.Snapshot
	healthErr  string
	store      *journal.Store
	saveErr    string
	lastSaved  time.Time

	// External file & date stamps for silent 2s hot-reload and midnight rollover
	stampMu      sync.Mutex
	journalStamp journal.FileStamp
	healthStamp  healthDirStamp
	watchedDate  string

	page          pageID
	activeMetric  trendMetric
	hoverTrendBar int
	detailsOpen   bool

	// Slide-over drawer state (lastDrawer preserved during smooth exit slide)
	drawerOpen bool
	lastDrawer drawerID

	// Event-triggered animated Kubai icon pulse counters
	syncPulse      int
	waterPulse     int
	navSwitchPulse int
	syncToast      string
	syncToastAt    time.Time

	// Custom meal drawer form state
	mealSlotIdx int
	mealName    string
	mealCalStr  string
	mealProtStr string
	mealErr     string

	// Weekly check-in drawer form state
	checkinDate   string
	checkinWeight string
	checkinWaist  string
	checkinNote   string
	checkinErr    string

	// Share poster drawer & cached 1200×1600 WYSIWYG render state
	shareHideWeight bool
	shareCacheKey   string
	sharePreviewBM  *ui.Bitmap
	sharePNG        []byte
	shareStatus     string
	shareStatusErr  bool
	shareSavedPath  string

	// Meal detail photo gallery drawer state
	detailMealID   string
	detailPhotoIdx int
}

func newHalcyonApp(syncDir, journalPath string, now time.Time) *halcyonApp {
	if syncDir == "" {
		syncDir = health.DefaultSyncDir()
	}
	if journalPath == "" {
		journalPath = journal.DefaultJournalPath()
	}
	todayStr := now.Format("2006-01-02")

	a := &halcyonApp{
		syncDir:         syncDir,
		journalPath:     journalPath,
		today:           now,
		todayStr:        todayStr,
		page:            pageToday,
		hoverTrendBar:   -1,
		checkinDate:     nextMondayOrToday(now),
		shareHideWeight: true,
	}

	st, err := journal.Load(journalPath)
	if err != nil {
		a.saveErr = err.Error()
		st = journal.NewDefault()
	}
	a.store = st
	if st.Migrated() {
		a.persist()
	}
	a.recordJournalStamp()
	a.stampMu.Lock()
	a.watchedDate = todayStr
	a.stampMu.Unlock()
	a.reloadHealth(false)
	return a
}

func (a *halcyonApp) recordJournalStamp() {
	st := journal.StatFile(a.journalPath)
	a.stampMu.Lock()
	a.journalStamp = st
	a.stampMu.Unlock()
}

func (a *halcyonApp) recordHealthStamp() {
	st := statHealthDir(a.syncDir)
	a.stampMu.Lock()
	a.healthStamp = st
	a.stampMu.Unlock()
}

// hasExternalChanges checks on-disk mtime/size and local date without
// triggering any UI redraw. Safe to call from background polling goroutines.
func (a *halcyonApp) hasExternalChanges(now time.Time) (dayChanged, journalChanged, healthChanged bool) {
	nowDate := now.Format("2006-01-02")
	curJ := journal.StatFile(a.journalPath)
	curH := statHealthDir(a.syncDir)

	a.stampMu.Lock()
	dayChanged = nowDate != a.watchedDate
	journalChanged = curJ != a.journalStamp
	healthChanged = curH != a.healthStamp
	a.stampMu.Unlock()
	return dayChanged, journalChanged, healthChanged
}

// syncExternalChanges reloads changed on-disk journal/health data or rolls
// over to a new local date. Must be called on the UI thread (or inside win.Update).
func (a *halcyonApp) syncExternalChanges(now time.Time) bool {
	dayChanged, journalChanged, healthChanged := a.hasExternalChanges(now)
	if !dayChanged && !journalChanged && !healthChanged {
		return false
	}
	if dayChanged {
		a.today = now
		a.todayStr = now.Format("2006-01-02")
		a.checkinDate = nextMondayOrToday(now)
		a.stampMu.Lock()
		a.watchedDate = a.todayStr
		a.stampMu.Unlock()
	}
	if journalChanged {
		if st, err := journal.Load(a.journalPath); err == nil {
			a.store = st
			a.saveErr = ""
		}
		a.recordJournalStamp()
	}
	if healthChanged || dayChanged {
		a.reloadHealth(false)
	}
	a.shareCacheKey = ""
	return true
}

func nextMondayOrToday(now time.Time) string {
	d := now
	for i := 0; i < 7; i++ {
		if d.Weekday() == time.Monday {
			return d.Format("2006-01-02")
		}
		d = d.AddDate(0, 0, 1)
	}
	return now.Format("2006-01-02")
}

func (a *halcyonApp) pageIndex() int {
	for i, p := range pageOrder {
		if p == a.page {
			return i
		}
	}
	return 0
}

func (a *halcyonApp) switchPage(p pageID) {
	if a.page == p {
		return
	}
	a.page = p
	a.navSwitchPulse++
	a.closeDrawer()
	a.hoverTrendBar = -1
}

func (a *halcyonApp) openDrawer(id drawerID) {
	a.lastDrawer = id
	a.drawerOpen = true
	a.mealErr = ""
	a.checkinErr = ""
}

func (a *halcyonApp) openMealDetail(mealID string) {
	a.detailMealID = mealID
	a.detailPhotoIdx = 0
	a.openDrawer(drawerMealDetail)
}

func (a *halcyonApp) toggleGroceryBought(idx int) {
	a.mutateAndPersist(func(st *journal.Store) {
		if st.MealPlan == nil || idx < 0 || idx >= len(st.MealPlan.Groceries) {
			return
		}
		st.MealPlan.Groceries[idx].Bought = !st.MealPlan.Groceries[idx].Bought
	})
}

func (a *halcyonApp) currentPosterData() posterData {
	day := a.todayEntry()
	plan := a.store.Plan
	hDay, _, hasHealth := a.todayHealth()
	sprint := journal.ComputeSprint(a.today, plan, a.store.WeeklyCheckins, day.LegStatus)
	return posterData{
		DateDot:       a.today.Format("2006.01.02"),
		DateISO:       a.todayStr,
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
		HideWeight:    a.shareHideWeight,
		CurrentWeight: sprint.CurrentWeight,
		TargetMinKg:   plan.TargetMinKg,
		Phase:         sprint.Phase,
		RemainingDays: sprint.RemainingDays,
		ProgressRatio: sprint.ProgressRatio,
	}
}

func (a *halcyonApp) ensureSharePreview() {
	d := a.currentPosterData()
	key := d.CacheKey()
	if key == a.shareCacheKey && a.sharePreviewBM != nil && len(a.sharePNG) > 0 {
		return
	}
	img, pngBytes, err := renderPosterPNG(d)
	if err != nil {
		a.shareStatus = fmt.Sprintf("渲染失败：%v", err)
		a.shareStatusErr = true
		return
	}
	a.shareCacheKey = key
	a.sharePreviewBM = ui.NewBitmap(img)
	a.sharePNG = pngBytes
}

func (a *halcyonApp) openShareDrawer() {
	a.shareStatus = ""
	a.shareStatusErr = false
	a.shareSavedPath = ""
	a.ensureSharePreview()
	a.openDrawer(drawerShare)
}

func (a *halcyonApp) copySharePoster() {
	a.ensureSharePreview()
	if len(a.sharePNG) == 0 {
		return
	}
	if err := copyPosterToClipboard(a.sharePNG); err != nil {
		a.shareStatus = fmt.Sprintf("复制失败：%v", err)
		a.shareStatusErr = true
		return
	}
	a.shareStatus = "已复制高清 PNG，可直接 ⌘V 粘贴"
	a.shareStatusErr = false
}

func (a *halcyonApp) saveSharePoster() {
	a.ensureSharePreview()
	if len(a.sharePNG) == 0 {
		return
	}
	saved, err := savePosterToDesktop(a.todayStr, a.sharePNG)
	if err != nil {
		a.shareStatus = fmt.Sprintf("保存失败：%v", err)
		a.shareStatusErr = true
		return
	}
	a.shareSavedPath = saved
	a.shareStatus = fmt.Sprintf("已保存 %s", filepath.Base(saved))
	a.shareStatusErr = false
}

func (a *halcyonApp) closeDrawer() {
	a.drawerOpen = false
}

func (a *halcyonApp) todayEntry() *journal.DayEntry {
	return a.store.Day(a.todayStr)
}

func (a *halcyonApp) todayHealth() (health.DaySummary, bool, bool) {
	return a.healthSnap.DayOrLatest(a.todayStr)
}

func (a *halcyonApp) reloadHealth(notify bool) {
	snap, err := health.LoadDir(a.syncDir)
	if err != nil {
		a.healthErr = fmt.Sprintf("未读取到 HealthSync 目录：%v", err)
		return
	}
	a.healthSnap = snap
	a.healthErr = ""
	a.recordHealthStamp()
	a.shareCacheKey = ""

	if d, exact, ok := snap.DayOrLatest(a.todayStr); ok && exact && d.HasSleep && d.SleepHours > 0 {
		entry := a.todayEntry()
		if entry.SleepHours == 0 {
			entry.SleepHours = d.SleepHours
		}
	}
	if notify {
		a.syncPulse++
		a.syncToastAt = time.Now()
		if snap.LatestFile != "" {
			a.syncToast = fmt.Sprintf("已同步 · %s", snap.GeneratedAt.Format("15:04"))
		} else {
			a.syncToast = "暂无新导出"
		}
	}
}

func (a *halcyonApp) persist() {
	if err := a.store.Save(a.journalPath); err != nil {
		a.saveErr = err.Error()
		return
	}
	a.saveErr = ""
	a.lastSaved = time.Now()
	a.recordJournalStamp()
	a.shareCacheKey = ""
}

// mutateAndPersist performs a flock-serialized read-modify-write against the
// latest on-disk journal so GUI actions never overwrite concurrent updates
// written by Cindy via halcyonctl.
func (a *halcyonApp) mutateAndPersist(fn func(st *journal.Store)) {
	updated, err := journal.Update(a.journalPath, func(st *journal.Store) error {
		fn(st)
		return nil
	})
	if err != nil {
		// Fall back to in-memory mutation so UI remains responsive even if disk write fails.
		fn(a.store)
		a.saveErr = err.Error()
		return
	}
	a.store = updated
	a.saveErr = ""
	a.lastSaved = time.Now()
	a.recordJournalStamp()
	a.shareCacheKey = ""
}

func (a *halcyonApp) addWater(delta int) {
	a.mutateAndPersist(func(st *journal.Store) {
		d := st.Day(a.todayStr)
		d.WaterMl += delta
		if d.WaterMl < 0 {
			d.WaterMl = 0
		}
		if d.WaterMl > 6000 {
			d.WaterMl = 6000
		}
	})
	a.waterPulse++
}

func (a *halcyonApp) adjustSleep(delta float64) {
	a.mutateAndPersist(func(st *journal.Store) {
		d := st.Day(a.todayStr)
		next := d.SleepHours
		if next == 0 {
			next = 7.5
		} else {
			next += delta
		}
		next = math.Round(next*2) / 2
		if next < 4 {
			next = 4
		}
		if next > 12 {
			next = 12
		}
		d.SleepHours = next
	})
}

func (a *halcyonApp) setCardioDone(done bool) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).CardioDone = done
	})
}

func (a *halcyonApp) setStretchDone(done bool) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).StretchDone = done
	})
}

func (a *halcyonApp) setStrengthAll(done bool) {
	a.mutateAndPersist(func(st *journal.Store) {
		d := st.Day(a.todayStr)
		d.Strength.Squats = done
		d.Strength.Pushups = done
		d.Strength.Plank = done
	})
}

func (a *halcyonApp) setLegStatus(status journal.LegStatus) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).LegStatus = status
	})
}

func (a *halcyonApp) setHypoglycemia(flag bool) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).Hypoglycemia = flag
	})
}

func (a *halcyonApp) setTodayNotes(notes string) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).Notes = notes
	})
}

func (a *halcyonApp) addPresetMeal(slot, name string, cal, pro int) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).AddMeal(slot, name, cal, pro, time.Now().Format("15:04"))
	})
}

func (a *halcyonApp) submitCustomMeal() {
	slots := []string{"早餐", "午餐", "晚餐", "加餐"}
	slot := slots[a.mealSlotIdx%len(slots)]
	name := strings.TrimSpace(a.mealName)
	if name == "" {
		a.mealErr = "请填写餐食名称"
		return
	}
	cal, err1 := strconv.Atoi(strings.TrimSpace(a.mealCalStr))
	if err1 != nil || cal <= 0 || cal > 4000 {
		a.mealErr = "请输入有效热量（1–4000 kcal）"
		return
	}
	pro := 0
	if ps := strings.TrimSpace(a.mealProtStr); ps != "" {
		v, err2 := strconv.Atoi(ps)
		if err2 != nil || v < 0 || v > 300 {
			a.mealErr = "请输入有效蛋白（0–300 g）"
			return
		}
		pro = v
	}
	a.mealErr = ""
	a.addPresetMeal(slot, name, cal, pro)
	a.mealName = ""
	a.mealCalStr = ""
	a.mealProtStr = ""
	a.closeDrawer()
}

func (a *halcyonApp) deleteMeal(id string) {
	a.mutateAndPersist(func(st *journal.Store) {
		st.Day(a.todayStr).RemoveMeal(id)
	})
}

func (a *halcyonApp) submitWeeklyCheckin() {
	date := strings.TrimSpace(a.checkinDate)
	if _, err := time.Parse("2006-01-02", date); err != nil {
		a.checkinErr = "日期格式需为 YYYY-MM-DD"
		return
	}
	w, err := strconv.ParseFloat(strings.TrimSpace(a.checkinWeight), 64)
	if err != nil || w < 35 || w > 180 {
		a.checkinErr = "请输入有效空腹体重（kg）"
		return
	}
	var waist float64
	if ws := strings.TrimSpace(a.checkinWaist); ws != "" {
		v, err := strconv.ParseFloat(ws, 64)
		if err != nil || v < 40 || v > 160 {
			a.checkinErr = "请输入有效腰围（cm）"
			return
		}
		waist = v
	}
	a.checkinErr = ""
	ck := journal.WeeklyCheckin{
		Date:     date,
		WeightKg: math.Round(w*10) / 10,
		WaistCm:  math.Round(waist*10) / 10,
		Note:     strings.TrimSpace(a.checkinNote),
	}
	a.mutateAndPersist(func(st *journal.Store) {
		st.UpsertWeeklyCheckin(ck)
	})
	a.checkinWeight = ""
	a.checkinWaist = ""
	a.checkinNote = ""
	a.closeDrawer()
}

func (a *halcyonApp) startWatch(ctx context.Context) {
	// 1. Silent 2s lightweight stat + midnight-rollover monitor (zero UI work unless changed).
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				dayCh, jCh, hCh := a.hasExternalChanges(now)
				if (dayCh || jCh || hCh) && a.win != nil {
					t := now
					a.win.Update(func() {
						a.syncExternalChanges(t)
					})
				}
			}
		}
	}()

	// 2. Instant OS file-watcher on HealthSync directory for immediate hot-reload.
	if a.syncDir == "" {
		return
	}
	w, err := mygo.WatchFiles(ctx, a.syncDir, mygo.FileWatchOptions{})
	if err != nil {
		return
	}
	journalBase := filepath.Base(a.journalPath)
	go func() {
		defer w.Close()
		for {
			events, err := w.Next(ctx)
			if err != nil {
				return
			}
			relevant := false
			for _, ev := range events {
				base := filepath.Base(ev.Path)
				if (strings.HasPrefix(base, "health-") && strings.HasSuffix(base, ".txt")) || base == journalBase {
					relevant = true
					break
				}
			}
			if relevant && a.win != nil {
				now := time.Now()
				dayCh, jCh, hCh := a.hasExternalChanges(now)
				if dayCh || jCh || hCh {
					a.win.Update(func() {
						a.syncExternalChanges(now)
					})
				}
			}
		}
	}()
}

// view renders the full two-column v3 Minimal Folio × Editorial Page spread.
func (a *halcyonApp) view(c *ui.Context) {
	c.SetTheme(halcyonTheme())

	// Native keyboard shortcuts
	if c.Shortcut(ui.Cmd, ui.Key1) {
		a.switchPage(pageToday)
	}
	if c.Shortcut(ui.Cmd, ui.Key2) {
		a.switchPage(pageTrends)
	}
	if c.Shortcut(ui.Cmd, ui.Key3) {
		a.switchPage(pageLog)
	}
	if c.Shortcut(ui.Cmd, ui.Key4) {
		a.switchPage(pageSprint)
	}
	if c.Shortcut(ui.Cmd, ui.KeyR) {
		a.reloadHealth(true)
	}
	if c.Shortcut(ui.Cmd, ui.KeyE) {
		a.openShareDrawer()
	}
	if a.drawerOpen && c.Shortcut(0, ui.KeyEscape) {
		a.closeDrawer()
	}

	c.Root().Background(colPage)

	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.renderFolioSpine(c)
		ui.Box(c).Width(1).Background(colFolioBorder)
		a.renderEditorialPage(c)
	})
}

func (a *halcyonApp) renderFolioSpine(c *ui.Context) {
	day := a.todayEntry()
	plan := a.store.Plan
	sprint := journal.ComputeSprint(a.today, plan, a.store.WeeklyCheckins, day.LegStatus)
	recent7 := a.healthSnap.Recent(7)

	ui.Column(c.Key("folio-spine")).
		Width(folioWidth).
		Shrink(0).
		Padding(20, 30, 26, 30).
		Justify(ui.SpaceBetween).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawFolioBackground(p, r)
		}).
		Children(func() {
			// Top header: clearance for macOS traffic lights + sprint day counter + serif wordmark.
			ui.Column(c).DragWindow().Children(func() {
				ui.Row(c).Height(22).AlignItems(ui.Center).Justify(ui.End).Children(func() {
					ui.Textf(c, "%02d / %d", sprint.DayIndex, plan.DurationDays).
						Font(fontSans).FontSize(11.5).FontWeight(500).FontFeatures("tnum").
						LetterSpacing(0.4).TextColor(ink3).SingleLine()
				})
				ui.Text(c, "Halcyon").
					Font(fontSerif).FontSize(30).FontWeight(500).LetterSpacing(-0.5).
					TextColor(ink1).Margin(18, 0, 0, 0).SingleLine()
			})

			// Center Folio Artifact Stage: 4 seamlessly feathered porcelain/glass sculptures
			// crossfading smoothly on tab switch.
			ui.Box(c.Key("folio-stage")).Grow(1).FillWidth().Margin(0, -22).Children(func() {
				for _, pid := range pageOrder {
					id := pid
					targetOp := float32(0)
					targetY := float32(8)
					if a.page == id {
						targetOp = 1
						targetY = 0
					}
					artBox := ui.Box(c.Key("art-"+string(id))).
						Absolute().
						Fill().
						PassThrough()
					op := artBox.AnimateTo("op", targetOp, ui.Animation{
						Duration: 220 * time.Millisecond,
						Ease:     ui.EaseOut,
					})
					dy := artBox.AnimateTo("dy", targetY, ui.Animation{
						Duration: 220 * time.Millisecond,
						Ease:     ui.EaseOut,
					})
					artBox.Translate(0, dy)
					if op > 0.005 {
						bm := folioBitmap(id)
						artBox.Draw(func(p *ui.Painter, r ui.Rect) {
							// Keep proportional stage bounds matching 376×440 aspect
							w := min(r.W, 376)
							h := min(r.H, 440)
							dst := ui.Rect{
								X: r.X + (r.W-w)/2,
								Y: r.Y + (r.H-h)/2,
								W: w,
								H: h,
							}
							drawFolioArtifact(p, dst, bm, op)
						})
					}
				}
			})

			// Contextual Folio Footer (matching v3's 4 screens)
			ui.Column(c).Padding(16, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(ui.RGBA(25, 28, 36, 0.08)).Children(func() {
				switch a.page {
				case pageTrends:
					a.renderFolioFootTrends(c, recent7)
				case pageLog:
					a.renderFolioFootLog(c, day, plan)
				case pageSprint:
					a.renderFolioFootSprint(c, sprint)
				default:
					a.renderFolioFootToday(c, sprint)
				}
			})
		})
}

func (a *halcyonApp) renderFolioFootToday(c *ui.Context, sprint journal.SprintSummary) {
	phaseLbl := "第一阶段"
	if sprint.Phase >= 2 {
		phaseLbl = "第二阶段"
	}
	syncStr := "Apple 健康 · 未同步"
	if !a.healthSnap.GeneratedAt.IsZero() {
		syncStr = "Apple 健康 · " + a.healthSnap.GeneratedAt.Format("15:04")
	}

	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
		ui.RichText(c,
			ui.Span{Text: fmt.Sprintf("%.1f", sprint.CurrentWeight), Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum"},
			ui.Span{Text: fmt.Sprintf(" → %.0f kg", a.store.Plan.TargetMinKg), Font: fontSans, Size: 12.5, Weight: 400, Color: ink3, Features: "tnum"},
		)
		ui.Text(c, phaseLbl).Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
	})

	// 26-tick quiet architectural sprint ruler with glacier-blue active day needle.
	nowIdx := int(math.Round(sprint.ProgressRatio * 25))
	if sprint.DayIndex <= 1 {
		nowIdx = 0
	}
	if nowIdx > 25 {
		nowIdx = 25
	}
	ui.Box(c).Height(16).FillWidth().Margin(12, 0, 10, 0).Draw(func(p *ui.Painter, r ui.Rect) {
		const ticks = 26
		for i := 0; i < ticks; i++ {
			x := r.X + (r.W-2.5)*float32(i)/float32(ticks-1)
			switch {
			case i == nowIdx:
				p.Fill(ui.Rect{X: x, Y: r.Y, W: 2.5, H: 16}, colCobalt, 1)
			case i%5 == 0:
				p.Fill(ui.Rect{X: x, Y: r.Y + 4, W: 1, H: 12}, ui.RGBA(25, 28, 36, 0.34), 0.5)
			default:
				p.Fill(ui.Rect{X: x, Y: r.Y + 10, W: 1, H: 6}, ui.RGBA(25, 28, 36, 0.16), 0.5)
			}
		}
	})

	ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
		ui.Text(c, syncStr).Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
		ui.Textf(c, "剩 %d 天", sprint.RemainingDays).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
	})
}

func (a *halcyonApp) renderFolioFootTrends(c *ui.Context, recent []health.DaySummary) {
	var sumSteps int
	var peakSteps int
	dateSpan := "—"
	if len(recent) > 0 {
		for _, d := range recent {
			sumSteps += d.Steps
			if d.Steps > peakSteps {
				peakSteps = d.Steps
			}
		}
		first, last := recent[0].Date, recent[len(recent)-1].Date
		if len(first) >= 10 {
			first = first[5:]
		}
		if len(last) >= 10 {
			last = last[5:]
		}
		dateSpan = first + " — " + last
	}

	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
		ui.RichText(c,
			ui.Span{Text: fmt.Sprintf("%.1fk", float64(sumSteps)/1000.0), Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum"},
			ui.Span{Text: " 步 / 7日", Font: fontSans, Size: 12.5, Weight: 400, Color: ink3},
		)
		ui.Textf(c, "峰 %.1fk", float64(peakSteps)/1000.0).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(colCobalt).SingleLine()
	})
	ui.Row(c).Justify(ui.SpaceBetween).Margin(10, 0, 0, 0).Children(func() {
		ui.Text(c, dateSpan).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
		ui.Text(c, "iCloud 同步").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
	})
}

func (a *halcyonApp) renderFolioFootLog(c *ui.Context, day *journal.DayEntry, plan journal.PlanConfig) {
	pct := int(math.Round(float64(day.WaterMl) / float64(plan.WaterMaxMl) * 100))
	if pct > 100 {
		pct = 100
	}

	row := ui.Row(c.Key("folio-water-hdr")).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Margin(0, 0, 8, 0)
	animWater := int(math.Round(float64(row.AnimateTo("w", float32(day.WaterMl), ui.Smooth))))
	animPct := int(math.Round(float64(row.AnimateTo("p", float32(pct), ui.Smooth))))
	row.Children(func() {
		ui.RichText(c,
			ui.Span{Text: fmt.Sprintf("%d", animWater), Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum"},
			ui.Span{Text: fmt.Sprintf(" / %d ml", plan.WaterMaxMl), Font: fontSans, Size: 12.5, Weight: 400, Color: ink3, Features: "tnum"},
		)
		ui.Textf(c, "%d%%", animPct).Font(fontSans).FontSize(11.5).FontWeight(600).FontFeatures("tnum").TextColor(colCobalt).SingleLine()
	})

	AnimatedProgressTrack(c, "folio-water-bar", float64(day.WaterMl)/float64(plan.WaterMaxMl), false, false, 0)

	ui.Row(c).Justify(ui.SpaceBetween).Margin(12, 0, 0, 0).Children(func() {
		if GhostButtonWithIcon(c.Key("folio-water-sub"), "minus", "250", toneSlate).Padding(4.5, 11).Clicked() {
			a.addWater(-250)
		}
		if SoftCobaltButtonWithIcon(c.Key("folio-water-add"), "droplet", "+250 ml").Padding(5, 13).Clicked() {
			a.addWater(250)
		}
	})
}

func (a *halcyonApp) renderFolioFootSprint(c *ui.Context, sprint journal.SprintSummary) {
	threshold := a.store.Plan.Phase2ThresholdKg()
	gap := sprint.CurrentWeight - threshold
	rightTxt := "已达二阶段线"
	rightCol := colCobalt
	if gap > 0 {
		rightTxt = fmt.Sprintf("距二阶段 %.1f", gap)
		rightCol = colAmber
	}
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
		ui.RichText(c,
			ui.Span{Text: fmt.Sprintf("%.1f", threshold), Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum"},
			ui.Span{Text: " kg 解锁", Font: fontSans, Size: 12.5, Weight: 400, Color: ink3},
		)
		ui.Text(c, rightTxt).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(rightCol).SingleLine()
	})
	ui.Row(c).Justify(ui.SpaceBetween).Margin(10, 0, 0, 0).Children(func() {
		ui.Text(c, "周一空腹称重").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
		ui.Text(c, sprint.EndDate).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
	})
}

func (a *halcyonApp) renderEditorialPage(c *ui.Context) {
	day := a.todayEntry()
	alert := journal.EvaluateSafety(*day, a.store.Plan)

	// Right main container with ivory cotton paper + misty glacier airwash shader.
	ui.Box(c.Key("editorial-page")).
		Grow(1).
		MinWidth(0).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawPageBackground(p, r)
		}).
		Children(func() {
			// Primary scrollable/flex page content
			ui.Column(c).
				Fill().
				Padding(20, 44, 28, 44).
				Children(func() {
					a.renderTopChrome(c, alert)

					// Slim Coral Safety Alert Strip (invisible unless red-line active)
					if alert.Triggered {
						ui.Row(c.Key("alert-strip")).
							Padding(9, 14).
							Radius(11).
							Background(colDangerBg).
							Border(1, colDangerLine).
							Margin(0, 0, 18, 0).
							Justify(ui.SpaceBetween).
							AlignItems(ui.Center).
							Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
									AnimatedKubaiIcon(c.Key("strip-alert-ic"), "shield-alert", 15.5, toneDanger, iconAnimOpt{Breathe: true})
									ui.Text(c, "触发安全红线 · 建议停练 2 天或加碳水 200 kcal").
										Font(fontSans).FontSize(12.5).FontWeight(500).TextColor(colDanger).SingleLine()
								})
								if LinkButtonWithIcon(c.Key("alert-open-body"), "查看", "arrow-up-right", colDanger, true).Clicked() {
									a.openDrawer(drawerBody)
								}
							})
					}

					// Active screen view with subtle crossfade + vertical glide entry.
					viewWrap := ui.Column(c.Key("view-" + string(a.page))).Grow(1).MinHeight(0)
					entered := ui.Local(viewWrap, "entered", func() bool { return false })
					pose := ui.Pose{}
					if !*entered {
						pose = ui.Pose{Y: 6, Fade: 0.72}
						*entered = true
						c.Invalidate()
					}
					viewWrap.AnimatePose(pose, ui.Animation{Duration: 190 * time.Millisecond, Ease: ui.EaseOut})
					viewWrap.Children(func() {
						switch a.page {
						case pageTrends:
							a.renderTrendsView(c)
						case pageLog:
							a.renderLogView(c)
						case pageSprint:
							a.renderSprintView(c)
						default:
							a.renderTodayView(c)
						}
					})
				})

			// Right-hand slide-over frosted drawers + smooth backdrop blur scrim
			a.renderDrawerOverlay(c)
		})
}

func (a *halcyonApp) renderTopChrome(c *ui.Context, alert journal.SafetyAlert) {
	weekdayShort := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	dateStr := fmt.Sprintf("%d 月 %d 日 · %s", int(a.today.Month()), a.today.Day(), weekdayShort[int(a.today.Weekday())])

	// 3-column symmetric chrome: date (left) | floating pill nav (center) | status + sync (right)
	ui.Grid(c.Key("top-chrome")).
		ColumnTracks(ui.Fr(1), ui.FitContent(), ui.Fr(1)).
		Height(42).
		Shrink(0).
		AlignItems(ui.Center).
		Margin(0, 0, 24, 0).
		DragWindow().
		Children(func() {
			// Left date
			ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
				ui.Text(c, dateStr).Font(fontSans).FontSize(12.5).FontWeight(500).TextColor(ink2).SingleLine()
				if a.syncToast != "" && time.Since(a.syncToastAt) < 2500*time.Millisecond {
					ui.Text(c, a.syncToast).Font(fontSans).FontSize(11).TextColor(colCobalt).SingleLine()
				}
			})

			// Center floating frosted capsule nav with real spring slider + animated Kubai Duotone icons
			if clicked := FloatingNavPill(c, a.pageIndex(), pageLabels, pageIcons, a.navSwitchPulse); clicked >= 0 && clicked < len(pageOrder) {
				a.switchPage(pageOrder[clicked])
			}

			// Right status pill + sync icon button
			ui.Row(c).Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
				pillBg, pillBorder, pillFg, pillText := colCobaltSoft, ui.RGBA(59, 110, 214, 0.18), colCobalt, "平稳"
				if alert.Triggered {
					pillBg, pillBorder, pillFg, pillText = colDangerSoft, colDangerLine, colDanger, "红线"
				}
				stBtn := ui.ButtonBase(c.Key("status-pill")).
					Padding(5, 12).
					Radius(radiusPill).
					Gap(6).
					AlignItems(ui.Center).
					Border(1, pillBorder).
					Cursor(ui.CursorPointer)
				if stBtn.Hovered() {
					if alert.Triggered {
						pillBg = ui.RGBA(207, 76, 67, 0.14)
					} else {
						pillBg = ui.RGBA(59, 110, 214, 0.16)
					}
				}
				stBtn.Background(stBtn.AnimateColor("bg", pillBg, ui.Animation{Duration: 150 * time.Millisecond}))
				if stBtn.Clicked() {
					a.openDrawer(drawerBody)
				}
				stBtn.Children(func() {
					if alert.Triggered {
						AnimatedKubaiIcon(c.Key("st-alert-ic"), "shield-alert", 13.5, toneDanger, iconAnimOpt{
							Trigger: stBtn.Hovered(),
							Breathe: true,
						})
					} else {
						ui.Box(c).Size(6, 6).Radius(3).Background(pillFg)
					}
					ui.Text(c, pillText).Font(fontSans).FontSize(12).FontWeight(500).TextColor(pillFg).SingleLine()
				})

				syncBtn := ui.ButtonBase(c.Key("sync-icon-btn")).
					Size(28, 28).
					Radius(14).
					Cursor(ui.CursorPointer).
					Center().
					Label("同步 Apple 健康")
				sBg := ui.Transparent
				sTone := toneSlate
				if syncBtn.Hovered() {
					sBg = ui.RGBA(25, 28, 36, 0.055)
					sTone = toneCobalt
				}
				syncBtn.Background(syncBtn.AnimateColor("bg", sBg, ui.Animation{Duration: 140 * time.Millisecond}))
				sPose := ui.Pose{}
				if syncBtn.Pressed() {
					sPose = ui.Pose{Scale: 0.92}
				}
				syncBtn.AnimatePose(sPose, ui.Snappy)
				if syncBtn.Clicked() {
					a.reloadHealth(true)
				}
				syncBtn.Children(func() {
					AnimatedKubaiIcon(c.Key("sync-ic"), "sync", 15.5, sTone, iconAnimOpt{
						Trigger: syncBtn.Hovered(),
						Pulse:   a.syncPulse,
					})
				})

				shareBtn := ui.ButtonBase(c.Key("share-icon-btn")).
					Size(28, 28).
					Radius(14).
					Cursor(ui.CursorPointer).
					Center().
					Label("分享今日手账")
				shBg := ui.Transparent
				shTone := toneSlate
				if a.drawerOpen && a.lastDrawer == drawerShare {
					shBg = ui.RGBA(74, 120, 212, 0.11)
					shTone = toneCobalt
				} else if shareBtn.Hovered() {
					shBg = ui.RGBA(25, 28, 36, 0.055)
					shTone = toneCobalt
				}
				shareBtn.Background(shareBtn.AnimateColor("bg", shBg, ui.Animation{Duration: 140 * time.Millisecond}))
				shPose := ui.Pose{}
				if shareBtn.Pressed() {
					shPose = ui.Pose{Scale: 0.92}
				}
				shareBtn.AnimatePose(shPose, ui.Snappy)
				if shareBtn.Clicked() {
					a.openShareDrawer()
				}
				shareBtn.Children(func() {
					AnimatedKubaiIcon(c.Key("share-ic"), "share", 15.5, shTone, iconAnimOpt{
						Trigger: shareBtn.Hovered() || (a.drawerOpen && a.lastDrawer == drawerShare),
					})
				})
			})
		})
}

package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/health"
	"halcyon/internal/journal"
)

func (a *halcyonApp) renderTodayView(c *ui.Context) {
	day := a.todayEntry()
	plan := a.store.Plan
	hDay, _, hasHealth := a.todayHealth()
	recent7 := a.healthSnap.Recent(7)
	sprint := journal.ComputeSprint(a.today, plan, a.store.WeeklyCheckins, day.LegStatus)
	sched := journal.ScheduleForWeekday(a.today.Weekday(), sprint.Phase, day.LegStatus)

	// Tier 1: 4 Sculptural Hero KPI Numbers (38pt Medium, crisp baseline hierarchy)
	a.renderQuietKPIRow(c, hDay, hasHealth, recent7, sched)

	// Tier 2: Balanced Equal-Height Dual Frosted Cards (Today Rhythm | Weekday Routine)
	ui.Grid(c).ColumnTracks(ui.Fr(1.06), ui.Fr(0.94)).Gap(20).Margin(20, 0, 0, 0).Children(func() {
		a.renderTodayRhythmCol(c, day, plan)
		a.renderTodayRoutineCol(c, day, sprint.Phase, sched)
	})

	// Tier 3: Full-Width Frosted Horizontal Card — Weekly 7-Day Visual Imprint
	a.renderWeeklyImprintCard(c, recent7, day)

	// Tier 4: Minimal Bottom Status Strip (sleep + calf segmented tabs + body check link)
	a.renderTodayFootStrip(c, day)
}

func (a *halcyonApp) renderQuietKPIRow(c *ui.Context, hDay health.DaySummary, hasHealth bool, recent []health.DaySummary, sched journal.DaySchedule) {
	stepsStr, calStr, distStr, flightStr := "—", "—", "—", "—"
	if hasHealth {
		stepsStr = formatIntComma(hDay.Steps)
		calStr = fmt.Sprintf("%.0f", hDay.ActiveCalories)
		distStr = fmt.Sprintf("%.2f", hDay.DistanceKm)
		flightStr = fmt.Sprintf("%d", hDay.FlightsClimbed)
	}

	avgSteps := health.AverageSteps(recent)
	peakSteps := 0
	for _, d := range recent {
		if d.Steps > peakSteps {
			peakSteps = d.Steps
		}
	}

	type kpiItem struct {
		key   string
		icon  string
		tone  iconTone
		label string
		val   string
		unit  string
		blue  bool
		tip   string
	}
	items := []kpiItem{
		{key: "kpi-steps", icon: "hiking-boot", tone: toneSlate, label: "步数", val: stepsStr, tip: fmt.Sprintf("7日均 %s · 峰 %s", formatIntComma(avgSteps), formatIntComma(peakSteps))},
		{key: "kpi-cal", icon: "flame", tone: toneCobalt, label: "活动能量", val: calStr, unit: "kcal", blue: true, tip: "目标 500–700 kcal"},
		{key: "kpi-dist", icon: "route", tone: toneSlate, label: "距离", val: distStr, unit: "km", tip: "Apple 健康今日汇总"},
		{key: "kpi-flights", icon: "ladder", tone: toneSlate, label: "爬楼", val: flightStr, unit: "层", tip: sched.WeekdayCN + " · " + sched.GearReminder},
	}

	ui.Grid(c).Columns(4).Gap(20).Padding(2, 0, 20, 0).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Children(func() {
		for _, it := range items {
			item := it
			col := ui.Column(c.Key(item.key)).Gap(6)
			hovered := col.Hovered()
			tipAlpha := col.AnimateTo("tip", boolToFloat(hovered), ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut})

			col.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), item.icon, 14.5, item.tone, iconAnimOpt{Trigger: hovered})
					ui.Text(c, item.label).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})

				vCol := ink1
				if item.blue {
					vCol = colCobalt
				}
				if item.unit != "" {
					ui.RichText(c,
						ui.Span{Text: item.val, Font: fontSans, Size: 38, Weight: 500, Color: vCol, Features: "tnum", LetterSpacing: -1.15},
						ui.Span{Text: " " + item.unit, Font: fontSans, Size: 13, Weight: 400, Color: ink3},
					)
				} else {
					ui.Text(c, item.val).Font(fontSans).FontSize(38).FontWeight(500).FontFeatures("tnum").LetterSpacing(-1.15).TextColor(vCol).SingleLine()
				}

				// Hover-revealed quiet secondary hint (absolute below number, zero layout jump)
				if tipAlpha > 0.01 {
					ui.Text(c, item.tip).
						Absolute().
						Left(0).
						Bottom(-17).
						Font(fontSans).
						FontSize(11).
						FontFeatures("tnum").
						TextColor(ink3).
						Opacity(tipAlpha).
						SingleLine()
				}
			})
		}
	})
}

func (a *halcyonApp) renderTodayRhythmCol(c *ui.Context, day *journal.DayEntry, plan journal.PlanConfig) {
	cals := day.TotalCalories()
	pro := day.TotalProtein()
	water := day.WaterMl
	proTarget := 120

	GlassCard(c.Key("today-rhythm-card"), 18, 22, func() {
		// Card Header: 今日节律 | 已记 N 餐
		ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 16, 0).Children(func() {
			ui.Text(c, "今日节律").Font(fontSans).FontSize(14).FontWeight(600).LetterSpacing(-0.1).TextColor(ink1).SingleLine()
			if LinkButtonWithIcon(c.Key("open-meals-link"), fmt.Sprintf("已记 %d 餐", len(day.Meals)), "arrow-up-right", ink3, true).Clicked() {
				a.openDrawer(drawerMeals)
			}
		})

		// 3 Minimal Smoothly-Animated Progress Bars
		ui.Column(c).Gap(16).Children(func() {
			valEase := ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.CubicBezier(0.22, 1, 0.36, 1)}

			// 1. Calories
			calBox := ui.Column(c.Key("prog-cal")).Gap(7)
			animCal := int(math.Round(float64(calBox.AnimateTo("v", float32(cals), valEase))))
			calTone := toneSlate
			if cals > plan.CalorieTargetMax {
				calTone = toneDanger
			}
			calBox.Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						AnimatedKubaiIcon(c.Key("ic"), "flame", 14.5, calTone, iconAnimOpt{Trigger: calBox.Hovered()})
						ui.Text(c, "热量").Font(fontSans).FontSize(13).FontWeight(500).TextColor(ink2).SingleLine()
					})
					ui.RichText(c,
						ui.Span{Text: fmt.Sprintf("%d", animCal), Font: fontSans, Size: 13.5, Weight: 600, Color: ink1, Features: "tnum"},
						ui.Span{Text: fmt.Sprintf(" / %d", plan.CalorieTargetMax), Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
					)
				})
				AnimatedProgressTrack(c, "bar-cal", float64(cals)/float64(plan.CalorieTargetMax), false, cals > plan.CalorieTargetMax, float64(plan.CalorieFloor)/float64(plan.CalorieTargetMax))
			})

			// 2. Protein (soft indigo glaze)
			proBox := ui.Column(c.Key("prog-pro")).Gap(7)
			animPro := int(math.Round(float64(proBox.AnimateTo("v", float32(pro), valEase))))
			proBox.Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						AnimatedKubaiIcon(c.Key("ic"), "egg", 14.5, toneSlate, iconAnimOpt{Trigger: proBox.Hovered()})
						ui.Text(c, "蛋白").Font(fontSans).FontSize(13).FontWeight(500).TextColor(ink2).SingleLine()
					})
					ui.RichText(c,
						ui.Span{Text: fmt.Sprintf("%d", animPro), Font: fontSans, Size: 13.5, Weight: 600, Color: ink1, Features: "tnum"},
						ui.Span{Text: fmt.Sprintf(" / %d g", proTarget), Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
					)
				})
				AnimatedProgressTrack(c, "bar-pro", float64(pro)/float64(proTarget), true, false, 0)
			})

			// 3. Hydration (with compact − / + Kubai Duotone steppers)
			watBox := ui.Column(c.Key("prog-water")).Gap(7)
			animWat := int(math.Round(float64(watBox.AnimateTo("v", float32(water), valEase))))
			watBox.Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						AnimatedKubaiIcon(c.Key("ic"), "droplet", 14.5, toneCobalt, iconAnimOpt{
							Trigger: watBox.Hovered(),
							Pulse:   a.waterPulse,
						})
						ui.Text(c, "饮水").Font(fontSans).FontSize(13).FontWeight(500).TextColor(ink2).SingleLine()
					})
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.RichText(c,
							ui.Span{Text: fmt.Sprintf("%d", animWat), Font: fontSans, Size: 13.5, Weight: 600, Color: ink1, Features: "tnum"},
							ui.Span{Text: fmt.Sprintf(" / %d", plan.WaterMaxMl), Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
						)
						if MiniStepButton(c.Key("today-water-sub"), "minus", "减少 250 ml 饮水", false).Clicked() {
							a.addWater(-250)
						}
						if MiniStepButton(c.Key("today-water-add"), "plus", "增加 250 ml 饮水", true).Clicked() {
							a.addWater(250)
						}
					})
				})
				AnimatedProgressTrack(c, "bar-water", float64(water)/float64(plan.WaterMaxMl), false, false, 0)
			})
		})

		// Quiet primary + secondary action pair pinned cleanly at bottom
		ui.Row(c).Gap(10).Margin(20, 0, 0, 0).AlignItems(ui.Center).Children(func() {
			if GlazeButtonWithIcon(c.Key("today-open-meals"), "plus", "记一餐").Clicked() {
				a.openDrawer(drawerMeals)
			}
			if GhostButtonWithIcon(c.Key("today-quick-water"), "droplet", "+250 ml", toneCobalt).Clicked() {
				a.addWater(250)
			}
		})
	}).Justify(ui.SpaceBetween)
}

func (a *halcyonApp) renderTodayRoutineCol(c *ui.Context, day *journal.DayEntry, phase int, sched journal.DaySchedule) {
	eff := journal.EffectiveSchedule(a.today.Weekday(), phase, *day)
	hasNote := eff.Note != ""

	GlassCard(c.Key("today-routine-card"), 18, 22, func() {
		ui.Column(c).Children(func() {
			// Card Header matching left card structure + optional subtle Cindy badge
			hdr := ui.Row(c.Key("routine-hdr")).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 12, 0)
			hdr.Children(func() {
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "dumbbell", 15.5, toneSlate, iconAnimOpt{Trigger: hdr.Hovered()})
					ui.Text(c, sched.WeekdayCN+"课表").Font(fontSans).FontSize(14).FontWeight(600).LetterSpacing(-0.1).TextColor(ink1).SingleLine()
					if eff.Badge != "" {
						ui.Box(c).
							Padding(2, 7).
							Radius(radiusPill).
							Background(colCobaltSoft).
							Border(1, colCobaltBorder).
							Children(func() {
								ui.Text(c, eff.Badge).Font(fontSans).FontSize(10.5).FontWeight(500).TextColor(colCobalt).SingleLine()
							})
					}
				})
				if LinkButtonWithIcon(c.Key("open-rules-link"), "护小腿守则", "info", ink3, true).Clicked() {
					a.openDrawer(drawerRules)
				}
			})

			ui.Text(c, eff.Title).Font(fontSans).FontSize(18).FontWeight(600).LetterSpacing(-0.35).TextColor(ink1).SingleLine()
			ui.Text(c, eff.Detail).Font(fontSans).FontSize(12).TextColor(ink3).Margin(4, 0, 0, 0).SingleLine()

			if hasNote {
				ui.Box(c).
					FillWidth().
					Margin(9, 0, 0, 0).
					Padding(5, 10).
					Radius(8).
					Background(ui.RGBA(74, 120, 212, 0.055)).
					BorderWidth(0, 0, 0, 2).
					BorderColor(ui.RGBA(74, 120, 212, 0.42)).
					Children(func() {
						ui.Text(c, truncateRunes(eff.Note, 52)).
							Font(fontSans).FontSize(11.5).LineHeight(1.38).TextColor(ink2)
					})
			}
		})

		divMargin := float32(14)
		rowGap := float32(10)
		if hasNote {
			divMargin = 10
			rowGap = 7
		}
		ui.Box(c).Height(1).FillWidth().Background(colLine).Margin(divMargin, 0, divMargin, 0)

		// 3 ultra-clean routine check rows (merge-safe writes)
		cardioDone := day.CardioDone
		stretchDone := day.StretchDone
		strengthDone := day.Strength.AllDone()
		ui.Column(c).Gap(rowGap).Children(func() {
			if RoutineCheckRow(c, "chk-today-cardio", &cardioDone, "有氧课表", eff.Duration) {
				a.setCardioDone(cardioDone)
			}
			if RoutineCheckRow(c, "chk-today-stretch", &stretchDone, "小腿拉伸", "30s × 2") {
				a.setStretchDone(stretchDone)
			}
			if RoutineCheckRow(c, "chk-today-strength", &strengthDone, "睡前保肌", "15 min") {
				a.setStrengthAll(strengthDone)
			}
		})
	}).Justify(ui.SpaceBetween)
}

func truncateRunes(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	return string(r[:maxRunes-1]) + "…"
}

// renderWeeklyImprintCard renders the lower full-width frosted horizontal card
// ("本周七日印记") with pure graphical 7-day rhythm bars & completion dots,
// grounding the lower visual weight without adding verbose prose.
func (a *halcyonApp) renderWeeklyImprintCard(c *ui.Context, recent []health.DaySummary, today *journal.DayEntry) {
	avgSteps := health.AverageSteps(recent)
	peakSteps := 0
	hitDays := 0
	for _, d := range recent {
		if d.Steps > peakSteps {
			peakSteps = d.Steps
		}
		if d.Steps >= 10000 || d.ActiveCalories >= 500 {
			hitDays++
		}
	}
	if peakSteps < 10000 {
		peakSteps = 10000
	}

	type slot struct {
		label     string
		steps     int
		activeCal float64
		isToday   bool
		hit       bool
		checked   bool
	}
	slots := make([]slot, 0, 7)
	weekdayCN := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
	if len(recent) > 0 {
		for i, d := range recent {
			isT := d.Date == a.todayStr || i == len(recent)-1
			lbl := d.Date
			if dt, err := time.Parse("2006-01-02", d.Date); err == nil {
				lbl = weekdayCN[int(dt.Weekday())]
			} else if len(lbl) >= 10 {
				lbl = lbl[5:]
			}
			if isT {
				lbl = "今日"
			}
			hit := d.Steps >= 10000 || d.ActiveCalories >= 500
			checked := hit
			if entry := a.store.Days[d.Date]; entry != nil {
				if entry.CardioDone || entry.StretchDone || entry.Strength.AllDone() {
					checked = true
				}
			}
			if isT && (today.CardioDone || today.StretchDone || today.Strength.AllDone()) {
				checked = true
			}
			slots = append(slots, slot{
				label:     lbl,
				steps:     d.Steps,
				activeCal: d.ActiveCalories,
				isToday:   isT,
				hit:       hit,
				checked:   checked,
			})
		}
	} else {
		for i := 6; i >= 0; i-- {
			dt := a.today.AddDate(0, 0, -i)
			lbl := weekdayCN[int(dt.Weekday())]
			if i == 0 {
				lbl = "今日"
			}
			slots = append(slots, slot{label: lbl, isToday: i == 0})
		}
	}

	GlassCard(c.Key("weekly-imprint-card"), 16, 22, func() {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Gap(22).Children(func() {
			// Left concise rhythm summary
			imprintLeft := ui.Column(c.Key("imprint-left")).Width(188).Shrink(0).Justify(ui.SpaceBetween)
			imprintLeft.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "chart-column-increasing", 14.5, toneCobalt, iconAnimOpt{Trigger: imprintLeft.Hovered()})
					ui.Text(c, "本周七日印记").Font(fontSans).FontSize(13.5).FontWeight(600).TextColor(ink1).SingleLine()
				})
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, "七日步数日均").Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
					ui.RichText(c,
						ui.Span{Text: formatIntComma(avgSteps), Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.6},
						ui.Span{Text: " 步", Font: fontSans, Size: 12, Weight: 400, Color: ink3},
					)
				})
				ui.Textf(c, "达标 %d / %d 天 · 点看趋势", hitDays, len(slots)).
					Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
			})

			// Subtle vertical divider
			ui.Box(c).Width(1).Background(colLine).Margin(4, 0)

			// Right 7-day graphical bars & check-in dots (click jumps to Trends)
			stripBtn := ui.ButtonBase(c.Key("weekly-imprint-strip")).
				Grow(1).
				FillHeight().
				Radius(10).
				Padding(4, 6).
				Cursor(ui.CursorPointer).
				Label("查看七日节律趋势")
			if stripBtn.Clicked() {
				a.switchPage(pageTrends)
			}
			stripBtn.Children(func() {
				ui.Grid(c).Columns(len(slots)).Gap(10).Fill().Children(func() {
					for idx, sl := range slots {
						s := sl
						frac := float32(s.steps) / float32(peakSteps)
						if frac < 0 {
							frac = 0
						}
						if frac > 1 {
							frac = 1
						}
						ui.Column(c.Key(fmt.Sprintf("imp-day-%d", idx))).
							Fill().
							AlignItems(ui.Center).
							Justify(ui.End).
							Gap(7).
							Children(func() {
								// Vertical rhythm capsule bar
								ui.Box(c).FillWidth().Grow(1).MinHeight(56).Draw(func(p *ui.Painter, r ui.Rect) {
									barW := min(float32(16), r.W*0.42)
									bx := r.X + (r.W-barW)/2
									// Subtle full-height track groove
									p.Fill(ui.Rect{X: bx, Y: r.Y + 6, W: barW, H: r.H - 6}, ui.RGBA(25, 28, 36, 0.045), barW/2)

									usableH := r.H - 6
									bh := max(10, usableH*frac)
									if s.steps == 0 {
										bh = 8
									}
									by := r.Y + r.H - bh
									barRect := ui.Rect{X: bx, Y: by, W: barW, H: bh}

									switch {
									case s.isToday:
										p.FillGradient(barRect, ui.LinearGradient{
											From:  colAccentTop,
											To:    ui.RGBA(118, 164, 244, 0.82),
											Angle: 180,
										}, barW/2)
									case s.hit:
										p.FillGradient(barRect, ui.LinearGradient{
											From:  ui.RGBA(74, 120, 212, 0.66),
											To:    ui.RGBA(130, 174, 246, 0.44),
											Angle: 180,
										}, barW/2)
									default:
										p.Fill(barRect, ui.RGBA(74, 120, 212, 0.20), barW/2)
									}
								})

								// Weekday / Today label + subtle check-in imprint dot
								ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
									lCol, lWt := ink3, 400
									if s.isToday {
										lCol, lWt = colCobalt, 600
									} else if s.hit {
										lCol, lWt = ink2, 500
									}
									ui.Text(c, s.label).Font(fontSans).FontSize(11).FontWeight(lWt).TextColor(lCol).SingleLine()

									// 6px completion imprint dot
									ui.Box(c).Size(6, 6).Draw(func(p *ui.Painter, r ui.Rect) {
										switch {
										case s.isToday && s.checked:
											p.Fill(r, colCobalt, 3)
										case s.checked:
											p.Fill(r, ui.RGBA(74, 120, 212, 0.52), 3)
										default:
											p.Stroke(r, ui.RGBA(25, 28, 36, 0.16), 3, 1)
										}
									})
								})
							})
					}
				})
			})
		})
	}).Margin(18, 0, 16, 0).Grow(1).MinHeight(144)
}

func (a *halcyonApp) renderTodayFootStrip(c *ui.Context, day *journal.DayEntry) {
	sleepLabel := "7.5h"
	if day.SleepHours > 0 {
		sleepLabel = fmt.Sprintf("%.1fh", day.SleepHours)
	}

	ui.Row(c).
		Padding(14, 0, 0, 0).
		BorderWidth(1, 0, 0, 0).
		BorderColor(colLine).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Children(func() {
			ui.Row(c).Gap(14).AlignItems(ui.Center).Children(func() {
				sleepBtn := ui.ButtonBase(c.Key("foot-sleep-btn")).Padding(2, 4).Radius(6).Gap(6).AlignItems(ui.Center).Cursor(ui.CursorPointer)
				if sleepBtn.Clicked() {
					a.openDrawer(drawerBody)
				}
				sleepTone := toneSlate
				if day.SleepHours > 0 && day.SleepHours < a.store.Plan.MinSleepHours {
					sleepTone = toneDanger
				}
				sleepBtn.Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "moon-star", 14.5, sleepTone, iconAnimOpt{Trigger: sleepBtn.Hovered()})
					ui.RichText(c,
						ui.Span{Text: "睡眠 ", Font: fontSans, Size: 12, Weight: 500, Color: ink2},
						ui.Span{Text: sleepLabel, Font: fontSans, Size: 12, Weight: 600, Color: ink1, Features: "tnum"},
					)
				})

				ui.Text(c, "·").Font(fontSans).FontSize(12).TextColor(ink4).SingleLine()

				legIdx := 0
				if day.LegStatus == journal.LegMildSoreness {
					legIdx = 1
				} else if day.LegStatus == journal.LegSharpPain {
					legIdx = 2
				}
				if SmoothSeg(c, "calf-seg", &legIdx, 48, true, "正常", "酸胀", "刺痛") {
					switch legIdx {
					case 1:
						a.setLegStatus(journal.LegMildSoreness)
					case 2:
						a.setLegStatus(journal.LegSharpPain)
					default:
						a.setLegStatus(journal.LegNormal)
					}
				}
			})

			if LinkButtonWithIcon(c.Key("foot-body-link"), "身体自检", "arrow-up-right", ink3, true).Clicked() {
				a.openDrawer(drawerBody)
			}
		})
}

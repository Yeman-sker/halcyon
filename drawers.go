package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

// renderDrawerOverlay paints the soft blurred scrim + spring slide-over frosted
// glass drawer housing all 7 progressive-disclosure panels.
func (a *halcyonApp) renderDrawerOverlay(c *ui.Context) {
	scrimTarget := float32(0)
	drawerTargetX := drawerWidth + 44
	if a.drawerOpen && a.lastDrawer != drawerNone {
		scrimTarget = 1
		drawerTargetX = 0
	}

	// Keep the overlay wrapper mounted so animations settle cleanly on close.
	wrap := ui.Box(c.Key("drawer-overlay-wrap")).Absolute().Fill().PassThrough()
	scrimProg := wrap.AnimateTo("scrim", scrimTarget, ui.Animation{
		Duration: 200 * time.Millisecond,
		Ease:     ui.EaseOut,
	})
	drawerX := wrap.AnimateTo("dx", drawerTargetX, ui.Snappy)

	if scrimProg <= 0.005 && drawerX >= drawerWidth+40 {
		return
	}

	wrap.Children(func() {
		// Blurred translucent backdrop scrim (click outside to dismiss)
		scrim := ui.Box(c.Key("drawer-scrim")).
			Absolute().
			Fill().
			Draw(func(p *ui.Painter, r ui.Rect) {
				if scrimProg > 0.005 {
					drawFrostedSurface(p, r, 0, ui.RGBA(24, 26, 32, 0.12*scrimProg), 5.5*scrimProg, 0.003)
				}
			})
		if !a.drawerOpen {
			scrim.PassThrough()
		} else if scrim.Clicked() {
			a.closeDrawer()
		}

		// Sliding frosted glass drawer panel
		panel := ui.Column(c.Key("drawer-panel")).
			Absolute().
			Top(16).
			Right(16).
			Bottom(16).
			Width(drawerWidth).
			Radius(radiusCard).
			Padding(22, 24).
			Justify(ui.SpaceBetween).
			Border(1, ui.RGBA(25, 28, 36, 0.10)).
			Shadow(0, 8, 32, -6, colShadowPop).
			InsetShadow(0, 1, 0, 0, colInnerHL).
			Draw(func(p *ui.Painter, r ui.Rect) {
				drawFrostedSurface(p, r, radiusCard, colGlassStrong, 28, 0.004)
			}).
			Translate(drawerX, 0)

		if !a.drawerOpen {
			panel.PassThrough()
		}

		panel.Children(func() {
			switch a.lastDrawer {
			case drawerMeals:
				a.renderDrawerMeals(c)
			case drawerRules:
				a.renderDrawerRules(c)
			case drawerBody:
				a.renderDrawerBody(c)
			case drawerCustomMeal:
				a.renderDrawerCustomMeal(c)
			case drawerDietRules:
				a.renderDrawerDietRules(c)
			case drawerWeightEntry:
				a.renderDrawerWeightEntry(c)
			case drawerStageRules:
				a.renderDrawerStageRules(c)
			case drawerShare:
				a.renderDrawerShare(c)
			case drawerMealDetail:
				a.renderDrawerMealDetail(c)
			}
		})
	})
}

func (a *halcyonApp) drawerHead(c *ui.Context, title string) {
	ui.Row(c).
		Padding(0, 0, 14, 0).
		Margin(0, 0, 16, 0).
		BorderWidth(0, 0, 1, 0).
		BorderColor(colLine).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Children(func() {
			ui.Text(c, title).Font(fontSans).FontSize(15).FontWeight(600).TextColor(ink1).SingleLine()
			cls := ui.ButtonBase(c.Key("drawer-close-x")).
				Size(28, 28).
				Radius(14).
				Cursor(ui.CursorPointer).
				Center().
				Label("关闭")
			bg := ui.Transparent
			xTone := toneMuted
			if cls.Hovered() {
				bg = ui.RGBA(25, 28, 36, 0.06)
				xTone = toneInk
			}
			cls.Background(cls.AnimateColor("bg", bg, ui.Animation{Duration: 130 * time.Millisecond}))
			clsPose := ui.Pose{}
			if cls.Pressed() {
				clsPose = ui.Pose{Scale: 0.92}
			}
			cls.AnimatePose(clsPose, ui.Snappy)
			if cls.Clicked() {
				a.closeDrawer()
			}
			cls.Children(func() {
				AnimatedKubaiIcon(c.Key("cls-ic"), "x", 14, xTone, iconAnimOpt{Trigger: cls.Hovered()})
			})
		})
}

func drawerSecLabel(c *ui.Context, title string) {
	ui.Text(c, title).Font(fontSans).FontSize(11.5).FontWeight(600).TextColor(ink3).Margin(0, 0, 8, 0).SingleLine()
}

func drawerParagraph(c *ui.Context, text string) {
	ui.Text(c, text).Font(fontSans).FontSize(12.5).LineHeight(1.65).TextColor(ink2)
}

// 1. Quick Meals Drawer
func (a *halcyonApp) renderDrawerMeals(c *ui.Context) {
	day := a.todayEntry()

	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		a.drawerHead(c, "快速记餐")

		drawerSecLabel(c, "点选预设")
		ui.Grid(c).Columns(2).Gap(8).Margin(0, 0, 18, 0).Children(func() {
			for i := 0; i < 4 && i < len(journal.CampusPresets); i++ {
				p := journal.CampusPresets[i]
				tile := ui.ButtonBase(c.Key(fmt.Sprintf("dr-preset-%d", i))).
					Padding(10, 12).
					Radius(11).
					Border(1, colLine).
					Justify(ui.Start).
					Cursor(ui.CursorPointer)
				bg := colGlass
				if tile.Hovered() {
					bg = colPureWhite
					tile.Border(1, colCobaltBorder)
				}
				tile.Background(bg)
				if tile.Clicked() {
					a.addPresetMeal(p.Slot, p.Short, p.Calories, p.ProteinG)
				}
				tile.Children(func() {
					ui.Column(c).Gap(3).Children(func() {
						ui.Text(c, p.Short).Font(fontSans).FontSize(12.5).FontWeight(600).TextColor(ink1).SingleLine()
						ui.Textf(c, "%d · %dg", p.Calories, p.ProteinG).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
					})
				})
			}
		})

		drawerSecLabel(c, "已记清单")
		ui.Scroll(c.Key("dr-meals-scroll")).Grow(1).Children(func() {
			if len(day.Meals) == 0 {
				ui.Text(c, "暂无记录").Font(fontSans).FontSize(12.5).TextColor(ink3)
				return
			}
			for _, m := range day.Meals {
				ui.Row(c).Padding(7, 0).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Justify(ui.SpaceBetween).Children(func() {
					ui.Text(c, m.Name).Font(fontSans).FontSize(12.5).TextColor(ink2).SingleLine()
					ui.Textf(c, "%d · %dg", m.Calories, m.ProteinG).Font(fontSans).FontSize(12.5).FontFeatures("tnum").TextColor(ink2).SingleLine()
				})
			}
		})
	})

	if GlazeButton(c.Key("dr-meals-done"), "完成").FillWidth().Clicked() {
		a.closeDrawer()
	}
}

// 2. Calf Protection & Routine Guide Drawer
func (a *halcyonApp) renderDrawerRules(c *ui.Context) {
	day := a.todayEntry()
	sprint := journal.ComputeSprint(a.today, a.store.Plan, a.store.WeeklyCheckins, day.LegStatus)
	sched := journal.ScheduleForWeekday(a.today.Weekday(), sprint.Phase, day.LegStatus)

	ui.Column(c).Grow(1).Children(func() {
		a.drawerHead(c, sched.WeekdayCN+"课表与护小腿守则")

		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, sched.Duration+"节奏")
			stepsText := ""
			for i, s := range sched.Steps {
				if i > 0 {
					stepsText += "\n"
				}
				stepsText += fmt.Sprintf("%d. %s", i+1, s)
			}
			drawerParagraph(c, stepsText)
		})

		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, "跑姿与必做拉伸")
			drawerParagraph(c, "全脚掌轻柔落地、小步幅高步频，穿厚底缓震慢跑鞋；每 15 min 变换跑向。跑后扶墙弓箭步拉伸小腿肚（直腿）与比目鱼肌（微屈），每侧 30s × 2–3 组。")
		})

		ui.Column(c).Children(func() {
			drawerSecLabel(c, "睡前 15 min 无跳跃保肌")
			drawerParagraph(c, "徒手深蹲 3×15 · 俯卧撑 3×12 · 平板支撑 3×45s。")
		})
	})

	if GhostButton(c.Key("dr-rules-close"), "收起").FillWidth().Clicked() {
		a.closeDrawer()
	}
}

// 3. Body Self-Check & Safety Redlines Drawer
func (a *halcyonApp) renderDrawerBody(c *ui.Context) {
	day := a.todayEntry()
	sleepTxt := "7.5h"
	if day.SleepHours > 0 {
		sleepTxt = fmt.Sprintf("%.1fh", day.SleepHours)
	}

	ui.Column(c).Grow(1).Children(func() {
		a.drawerHead(c, "身体自检与止损红线")

		ui.Column(c).Margin(0, 0, 18, 0).Children(func() {
			drawerSecLabel(c, "昨晚睡眠（底线 7.5 h）")
			ui.Row(c).Padding(10, 14).Radius(10).Background(colWell).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				if GhostButtonWithIcon(c.Key("dr-sleep-sub"), "minus", "0.5h", toneSlate).Padding(4, 10).Clicked() {
					a.adjustSleep(-0.5)
				}
				sCol := ink1
				if day.SleepHours > 0 && day.SleepHours < a.store.Plan.MinSleepHours {
					sCol = colDanger
				}
				ui.Text(c, sleepTxt).Font(fontSans).FontSize(18).FontWeight(600).FontFeatures("tnum").TextColor(sCol).SingleLine()
				if GhostButtonWithIcon(c.Key("dr-sleep-add"), "plus", "0.5h", toneCobalt).Padding(4, 10).Clicked() {
					a.adjustSleep(0.5)
				}
			})
		})

		ui.Column(c).Margin(0, 0, 18, 0).Children(func() {
			drawerSecLabel(c, "低血糖 / 代谢报警")
			hypo := day.Hypoglycemia
			if RoutineCheckRow(c, "dr-hypo-chk", &hypo, "今日出现头晕、眼前发黑或手抖", "") {
				a.setHypoglycemia(hypo)
			}
		})

		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, "三条止损红线")
			drawerParagraph(c, "出现关节/胫骨/跟腱刺痛、上课低血糖头晕、或睡眠不足 7.5 小时，立即停练 2 天或上调碳水 200–300 kcal。")
		})

		ui.Column(c).Children(func() {
			drawerSecLabel(c, "今日手账随笔")
			notes := day.Notes
			if ui.TextArea(c.Key("dr-notes"), &notes).Placeholder("记录配速、食堂避坑或身体感受…").Height(76).Label("今日随笔").Changed() {
				a.setTodayNotes(notes)
			}
		})
	})

	if GlazeButton(c.Key("dr-body-ok"), "确认").FillWidth().Clicked() {
		a.closeDrawer()
	}
}

// 4. Custom Meal Drawer
func (a *halcyonApp) renderDrawerCustomMeal(c *ui.Context) {
	ui.Column(c).Grow(1).Gap(10).Children(func() {
		a.drawerHead(c, "自定义记餐")
		SmoothSeg(c, "dr-meal-slot", &a.mealSlotIdx, 56, false, "早餐", "午餐", "晚餐", "加餐")
		ui.TextInput(c.Key("dr-cm-name"), &a.mealName).Placeholder("餐食名称，如：去皮卤鸡腿 + 过水生菜").Label("餐食名称")
		ui.TextInput(c.Key("dr-cm-cal"), &a.mealCalStr).Placeholder("热量 (kcal)").Label("热量")
		ui.TextInput(c.Key("dr-cm-pro"), &a.mealProtStr).Placeholder("蛋白质 (g)").Label("蛋白质")
		if a.mealErr != "" {
			ui.Text(c, a.mealErr).Font(fontSans).FontSize(12).TextColor(colDanger)
		}
	})

	if GlazeButton(c.Key("dr-cm-submit"), "记入今日").FillWidth().Clicked() {
		a.submitCustomMeal()
	}
}

// 5. Diet Rules Drawer
func (a *halcyonApp) renderDrawerDietRules(c *ui.Context) {
	ui.Column(c).Grow(1).Children(func() {
		a.drawerHead(c, "校园饮食准则")
		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, "热量与蛋白")
			drawerParagraph(c, "每日 1500–1600 kcal（底线 1400），蛋白 110–130 g，白开水 2500–3000 ml。")
		})
		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, "午餐 211 过油")
			drawerParagraph(c, "米饭减半（1 拳）+ 2 份清汤过油素菜 + 大份去皮鸡腿/卤牛肉/清蒸鱼。")
		})
		ui.Column(c).Children(func() {
			drawerSecLabel(c, "60 天红线")
			drawerParagraph(c, "彻底断绝含糖饮料、奶茶、零食、油炸、炒饭炒面、夜宵与地三鲜/红烧茄子等吸油菜。")
		})
	})

	if GhostButton(c.Key("dr-diet-close"), "收起").FillWidth().Clicked() {
		a.closeDrawer()
	}
}

// 6. Weight Entry & Milestones Drawer
func (a *halcyonApp) renderDrawerWeightEntry(c *ui.Context) {
	ui.Column(c).Grow(1).MinHeight(0).Gap(10).Children(func() {
		a.drawerHead(c, "周一空腹复盘")
		ui.TextInput(c.Key("dr-wk-date"), &a.checkinDate).Placeholder("日期 YYYY-MM-DD").Label("日期")
		ui.TextInput(c.Key("dr-wk-kg"), &a.checkinWeight).Placeholder("空腹体重 (kg)").Label("空腹体重")
		ui.TextInput(c.Key("dr-wk-waist"), &a.checkinWaist).Placeholder("腰围 (cm，选填)").Label("腰围")
		ui.TextInput(c.Key("dr-wk-note"), &a.checkinNote).Placeholder("简短备注").Label("备注")
		if a.checkinErr != "" {
			ui.Text(c, a.checkinErr).Font(fontSans).FontSize(12).TextColor(colDanger)
		}

		ui.Column(c).Grow(1).MinHeight(0).Margin(8, 0, 0, 0).Children(func() {
			drawerSecLabel(c, "已记里程碑")
			ui.Scroll(c.Key("dr-milestones-scroll")).Grow(1).Children(func() {
				for i := len(a.store.WeeklyCheckins) - 1; i >= 0; i-- {
					ck := a.store.WeeklyCheckins[i]
					wk := "初始"
					if ck.Week > 0 {
						wk = fmt.Sprintf("第 %d 周", ck.Week)
					}
					ui.Row(c).Padding(7, 0).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Justify(ui.SpaceBetween).Children(func() {
						ui.Text(c, wk+" · "+ck.Date).Font(fontSans).FontSize(12).FontFeatures("tnum").TextColor(ink2).SingleLine()
						ui.Textf(c, "%.1f kg", ck.WeightKg).Font(fontSans).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(ink1).SingleLine()
					})
				}
			})
		})
	})

	if GlazeButton(c.Key("dr-wk-submit"), "写入里程碑").FillWidth().Clicked() {
		a.submitWeeklyCheckin()
	}
}

// 7. Stage Rules Drawer
func (a *halcyonApp) renderDrawerStageRules(c *ui.Context) {
	ui.Column(c).Grow(1).Children(func() {
		a.drawerHead(c, "两阶段路线")
		ui.Column(c).Margin(0, 0, 16, 0).Children(func() {
			drawerSecLabel(c, "第一阶段（第 1–3 周）")
			drawerParagraph(c, "破冰减重 6–8 斤。周一三五操场走跑交替/大步快走 60m；周二四六爬楼+排酸 55m；周日全休。")
		})
		ui.Column(c).Children(func() {
			drawerSecLabel(c, "第二阶段（第 4–8 周）")
			drawerParagraph(c, fmt.Sprintf("体重降至 %.0f kg 以下且小腿无不适触发：过渡至连续慢跑 45–55m + 每周 2 次间歇变速跑。", a.store.Plan.Phase2ThresholdKg()))
		})
	})

	if GhostButton(c.Key("dr-stage-close"), "收起").FillWidth().Clicked() {
		a.closeDrawer()
	}
}

// 8. Share Collector Poster Drawer (⌘E)
func (a *halcyonApp) renderDrawerShare(c *ui.Context) {
	a.ensureSharePreview()

	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		a.drawerHead(c, "分享今日手账")

		// Live WYSIWYG 3:4 collector poster thumbnail (exact 1200×1600 pixels)
		ui.Box(c).FillWidth().Center().Margin(2, 0, 14, 0).Children(func() {
			frame := ui.Box(c.Key("share-poster-frame")).
				Size(264, 352).
				Radius(14).
				Border(1, ui.RGBA(55, 59, 68, 0.12)).
				Shadow(0, 12, 28, -10, colShadowPop).
				Clip()
			frame.Children(func() {
				if a.sharePreviewBM != nil {
					ui.Image(c, a.sharePreviewBM).Size(264, 352).Radius(14)
				}
			})
		})

		// Privacy toggle: hide 84kg weight metrics by default
		privRow := ui.ButtonBase(c.Key("share-privacy-toggle")).
			FillWidth().
			Padding(10, 14).
			Radius(11).
			Background(colWell).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Cursor(ui.CursorPointer).
			Label("隐藏体重数字")
		if privRow.Clicked() {
			a.shareHideWeight = !a.shareHideWeight
			a.shareStatus = ""
			a.shareSavedPath = ""
			a.ensureSharePreview()
		}
		privRow.Children(func() {
			privPulse := 0
			if a.shareHideWeight {
				privPulse = 1
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				AnimatedKubaiIcon(c.Key("priv-ic"), "eye-off", 14.5, toneSlate, iconAnimOpt{
					Trigger: privRow.Hovered(),
					Pulse:   privPulse,
				})
				ui.Column(c).Gap(1).Children(func() {
					ui.Text(c, "隐藏体重数字").Font(fontSans).FontSize(12.5).FontWeight(500).TextColor(ink1).SingleLine()
					ui.Text(c, "仅展示今日运动战绩与打卡印记").Font(fontSans).FontSize(10.5).TextColor(ink3).SingleLine()
				})
			})

			// Smooth macOS-style glacier cobalt capsule switch
			sw := ui.Box(c.Key("share-priv-sw")).Size(36, 20).Radius(10).Shrink(0)
			prog := sw.AnimateTo("on", boolToFloat(a.shareHideWeight), ui.Snappy)
			sw.Draw(func(p *ui.Painter, r ui.Rect) {
				track := ui.RGBA(25, 28, 36, 0.16).Mix(colCobalt, prog)
				p.Fill(r, track, 10)
				tx := r.X + 2 + prog*16
				p.Fill(ui.Rect{X: tx, Y: r.Y + 2, W: 16, H: 16}, colPureWhite, 8)
			})
		})

		// Quiet export status + optional Reveal in Finder link
		if a.shareStatus != "" {
			stCol := colCobalt
			if a.shareStatusErr {
				stCol = colDanger
			}
			ui.Row(c).Margin(12, 2, 0, 2).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
				ui.Text(c, a.shareStatus).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(stCol).SingleLine()
				if a.shareSavedPath != "" {
					if LinkButtonWithIcon(c.Key("share-reveal-finder"), "在访达中显示", "folder-open", colCobalt, false).Clicked() {
						revealInFinder(a.shareSavedPath)
					}
				}
			})
		}
	})

	// Primary dual actions: Copy PNG to clipboard | Save PNG to Desktop
	ui.Grid(c).Columns(2).Gap(10).Children(func() {
		if GlazeButtonWithIcon(c.Key("share-copy-btn"), "copy", "复制图片").FillWidth().Clicked() {
			a.copySharePoster()
		}
		if GhostButtonWithIcon(c.Key("share-save-btn"), "download", "保存 PNG", toneCobalt).FillWidth().Clicked() {
			a.saveSharePoster()
		}
	})
}

// 9. Meal Photo Gallery & Detail Drawer
func (a *halcyonApp) renderDrawerMealDetail(c *ui.Context) {
	day := a.todayEntry()
	meal := day.FindMeal(a.detailMealID)
	if meal == nil {
		ui.Column(c).Grow(1).Children(func() {
			a.drawerHead(c, "餐食详情")
			ui.Box(c).Grow(1).Center().Children(func() {
				ui.Text(c, "该条餐食记录已不存在").Font(fontSans).FontSize(13).TextColor(ink3)
			})
		})
		if GhostButton(c.Key("dr-md-close"), "关闭").FillWidth().Clicked() {
			a.closeDrawer()
		}
		return
	}

	if a.detailPhotoIdx < 0 || a.detailPhotoIdx >= len(meal.Photos) {
		a.detailPhotoIdx = 0
	}

	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		a.drawerHead(c, "餐食详情")

		// Slot pill + time + Meal Name + Macro chips
		ui.Column(c).Gap(8).Margin(0, 0, 14, 0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Padding(3, 9).Radius(6).Background(colCobaltSoft).Children(func() {
					ui.Text(c, meal.Slot).Font(fontSans).FontSize(11).FontWeight(600).TextColor(colCobalt).SingleLine()
				})
				ui.Text(c, meal.LoggedAt).Font(fontSans).FontSize(12).FontFeatures("tnum").TextColor(ink3).SingleLine()
			})
			ui.Text(c, meal.Name).Font(fontSans).FontSize(17).FontWeight(600).LetterSpacing(-0.3).TextColor(ink1)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Row(c).Padding(4, 10).Radius(8).Background(colWell).Gap(5).AlignItems(ui.Center).Children(func() {
					DuotoneIcon(c, "flame", 13, toneSlate)
					ui.Textf(c, "%d kcal", meal.Calories).Font(fontSans).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(ink1).SingleLine()
				})
				ui.Row(c).Padding(4, 10).Radius(8).Background(colWell).Gap(5).AlignItems(ui.Center).Children(func() {
					DuotoneIcon(c, "egg", 13, toneCobalt)
					ui.Textf(c, "%d g 蛋白", meal.ProteinG).Font(fontSans).FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(colCobalt).SingleLine()
				})
			})
		})

		// High-res aspect-preserving meal photo gallery
		if len(meal.Photos) > 0 {
			activeRef := meal.Photos[a.detailPhotoIdx]
			ui.Box(c.Key("md-hero-frame")).
				FillWidth().
				Height(248).
				Radius(12).
				Background(ui.RGBA(25, 28, 36, 0.032)).
				Border(1, colLine).
				Center().
				Clip().
				Children(func() {
					if bm, w, h, ok := loadMealPhotoBitmap(a.journalPath, activeRef, photoFull); ok {
						fw, fh := fitContain(w, h, 314, 236)
						ui.Image(c.Key(fmt.Sprintf("md-full-%d", a.detailPhotoIdx)), bm).
							Size(fw, fh).
							Radius(8)
					} else {
						ui.Text(c, "照片文件暂不可读").Font(fontSans).FontSize(12).TextColor(ink3)
					}
				})

			// Multi-photo thumbnail switcher strip
			if len(meal.Photos) > 1 {
				ui.Row(c).Gap(8).Margin(10, 0, 0, 0).AlignItems(ui.Center).Children(func() {
					for i, ref := range meal.Photos {
						idx := i
						selected := idx == a.detailPhotoIdx
						bdrCol := colLine
						bdrW := float32(1)
						if selected {
							bdrCol = colCobalt
							bdrW = 2
						}
						btn := ui.ButtonBase(c.Key(fmt.Sprintf("md-thumb-%d", idx))).
							Size(52, 52).
							Radius(9).
							Border(bdrW, bdrCol).
							Center().
							Clip().
							Cursor(ui.CursorPointer).
							Label(fmt.Sprintf("查看第 %d 张照片", idx+1))
						if btn.Clicked() {
							a.detailPhotoIdx = idx
						}
						btn.Children(func() {
							if bm, _, _, ok := loadMealPhotoBitmap(a.journalPath, ref, photoThumb); ok {
								ui.Image(c, bm).Size(48, 48).Radius(7)
							}
						})
					}
					ui.Textf(c, "%d / %d", a.detailPhotoIdx+1, len(meal.Photos)).
						Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).Margin(0, 0, 0, 4).SingleLine()
				})
			}
		} else {
			ui.Box(c).
				FillWidth().
				Height(156).
				Radius(12).
				Background(colWell).
				Border(1, colLine).
				Center().
				Children(func() {
					ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
						DuotoneIcon(c, "utensils", 22, toneMuted)
						ui.Text(c, "暂无实拍照片 · 发餐照给 Cindy 可自动归档").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
					})
				})
		}

		// Optional Cindy review note
		if note := strings.TrimSpace(meal.Note); note != "" {
			ui.Column(c).
				FillWidth().
				Margin(14, 0, 0, 0).
				Padding(10, 12).
				Radius(10).
				Background(ui.RGBA(74, 120, 212, 0.055)).
				BorderWidth(0, 0, 0, 2.5).
				BorderColor(ui.RGBA(74, 120, 212, 0.45)).
				Gap(4).
				Children(func() {
					ui.Text(c, "Cindy 简评").Font(fontSans).FontSize(11).FontWeight(600).TextColor(colCobalt).SingleLine()
					ui.Text(c, note).Font(fontSans).FontSize(12.5).LineHeight(1.5).TextColor(ink2)
				})
		}
	})

	// Bottom delete button
	delBtn := ui.ButtonBase(c.Key("dr-md-delete")).
		FillWidth().
		Padding(8, 12).
		Radius(radiusBtn).
		Border(1, colDangerLine).
		Gap(6).
		Center().
		Cursor(ui.CursorPointer)
	delBg := colDangerSoft
	if delBtn.Hovered() {
		delBg = ui.RGBA(207, 76, 67, 0.14)
	}
	delBtn.Background(delBtn.AnimateColor("bg", delBg, ui.Animation{Duration: 130 * time.Millisecond}))
	if delBtn.Clicked() {
		a.deleteMeal(meal.ID)
		a.closeDrawer()
	}
	delBtn.Children(func() {
		AnimatedKubaiIcon(c.Key("ic"), "trash", 14, toneDanger, iconAnimOpt{Trigger: delBtn.Hovered()})
		ui.Text(c, "删除这顿记录").Font(fontSans).FontSize(12).FontWeight(500).TextColor(colDanger).SingleLine()
	})
}

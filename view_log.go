package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

type v3Preset struct {
	slot string
	name string
	cal  int
	pro  int
}

var v3MealPresets = []v3Preset{
	{slot: "早餐", name: "标准早餐", cal: 400, pro: 22},
	{slot: "午餐", name: "211 午餐", cal: 600, pro: 42},
	{slot: "晚餐", name: "高蛋白晚餐", cal: 450, pro: 45},
	{slot: "加餐", name: "即食鸡胸", cal: 150, pro: 28},
	{slot: "加餐", name: "蛋白粉", cal: 120, pro: 24},
	{slot: "饮品", name: "纯黑咖啡", cal: 5, pro: 0},
}

func (a *halcyonApp) renderLogView(c *ui.Context) {
	day := a.todayEntry()
	plan := a.store.Plan

	// Top header: 饮食 | 控卡准则  + 自定义
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 18, 0).Children(func() {
		ui.Text(c, "饮食").Font(fontSans).FontSize(24).FontWeight(500).LetterSpacing(-0.5).TextColor(ink1).SingleLine()
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			if LinkButtonWithIcon(c.Key("open-diet-rules"), "控卡准则", "info", ink3, true).Clicked() {
				a.openDrawer(drawerDietRules)
			}
			if GlazeButtonWithIcon(c.Key("open-custom-meal"), "plus", "自定义").Clicked() {
				a.openDrawer(drawerCustomMeal)
			}
		})
	})

	// Compact 3-Column Macro Telemetry Glass Bar (prevents lower-half emptiness & sharpens hierarchy)
	cals := day.TotalCalories()
	pro := day.TotalProtein()
	remCal := plan.CalorieTargetMax - cals
	remLbl := "今日余量"
	remCol := colCobalt
	remVal := formatIntComma(remCal)
	if remCal < 0 {
		remLbl = "超出上限"
		remCol = colDanger
		remVal = formatIntComma(-remCal)
	}
	GlassCard(c.Key("log-macro-strip"), 16, 22, func() {
		ui.Grid(c).Columns(3).Gap(26).Children(func() {
			mCal := ui.Column(c.Key("log-m-cal")).Gap(8)
			mCal.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "flame", 14.5, toneSlate, iconAnimOpt{Trigger: mCal.Hovered()})
					ui.Text(c, "已摄入热量").Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: formatIntComma(cals), Font: fontSans, Size: 26, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: fmt.Sprintf(" / %d kcal", plan.CalorieTargetMax), Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
				)
				AnimatedProgressTrack(c, "log-bar-cal", float64(cals)/float64(plan.CalorieTargetMax), false, cals > plan.CalorieTargetMax, float64(plan.CalorieFloor)/float64(plan.CalorieTargetMax))
			})

			mRem := ui.Column(c.Key("log-m-rem")).Gap(8)
			mRem.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "sun", 14.5, toneCobalt, iconAnimOpt{Trigger: mRem.Hovered()})
					ui.Text(c, remLbl).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: remVal, Font: fontSans, Size: 26, Weight: 500, Color: remCol, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: " kcal", Font: fontSans, Size: 12, Weight: 400, Color: ink3},
				)
				ui.Textf(c, "营养底线 %d · 已记 %d 餐", plan.CalorieFloor, len(day.Meals)).Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
			})

			mPro := ui.Column(c.Key("log-m-pro")).Gap(8)
			mPro.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "egg", 14.5, toneSlate, iconAnimOpt{Trigger: mPro.Hovered()})
					ui.Text(c, "蛋白质").Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: fmt.Sprintf("%d", pro), Font: fontSans, Size: 26, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: " / 120 g", Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
				)
				AnimatedProgressTrack(c, "log-bar-pro", float64(pro)/120.0, true, false, 0)
			})
		})
	}).Margin(0, 0, 16, 0)

	// 3×2 Minimal Frosted Glass Preset Grid (hover lifts 1.5px + soft cobalt border)
	ui.Grid(c).Columns(3).Gap(10).Margin(0, 0, 16, 0).Children(func() {
		for i, p := range v3MealPresets {
			preset := p
			tile := ui.ButtonBase(c.Key(fmt.Sprintf("v3-preset-%d", i))).
				Padding(14, 16).
				Radius(radiusPreset).
				Justify(ui.Start).
				InsetShadow(0, 1, 0, 0, colInnerHL).
				Cursor(ui.CursorPointer)

			bg := colGlass
			bdr := colLine
			pose := ui.Pose{}
			if tile.Pressed() {
				pose = ui.Pose{Scale: 0.98}
				bg = colPureWhite
			} else if tile.Hovered() {
				pose = ui.Pose{Y: -1.5}
				bg = colPureWhite
				bdr = ui.RGBA(59, 110, 214, 0.30)
			}
			tile.Background(tile.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond})).
				Border(1, tile.AnimateColor("bdr", bdr, ui.Animation{Duration: 140 * time.Millisecond})).
				AnimatePose(pose, ui.Snappy)

			if tile.Clicked() {
				a.addPresetMeal(preset.slot, preset.name, preset.cal, preset.pro)
			}

			tile.Children(func() {
				ui.Column(c).Gap(4).Children(func() {
					ui.Text(c, preset.name).Font(fontSans).FontSize(13.5).FontWeight(600).TextColor(ink1).SingleLine()
					ui.Textf(c, "%d kcal · %dg", preset.cal, preset.pro).Font(fontSans).FontSize(12).FontFeatures("tnum").TextColor(ink3).SingleLine()
				})
			})
		}
	})

	// Today's Quiet Meal Ledger Glass Card (fills remaining height cleanly)
	GlassCard(c, 18, 22, func() {
		ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Margin(0, 0, 8, 0).Children(func() {
			ui.Text(c, "今日记录").Font(fontSans).FontSize(14).FontWeight(600).TextColor(ink1).SingleLine()
			ui.RichText(c,
				ui.Span{Text: fmt.Sprintf("%d", day.TotalCalories()), Font: fontSans, Size: 12.5, Weight: 600, Color: ink1, Features: "tnum"},
				ui.Span{Text: fmt.Sprintf(" / %d kcal · ", plan.CalorieTargetMax), Font: fontSans, Size: 12.5, Weight: 400, Color: ink2, Features: "tnum"},
				ui.Span{Text: fmt.Sprintf("%d", day.TotalProtein()), Font: fontSans, Size: 12.5, Weight: 600, Color: colCobalt, Features: "tnum"},
				ui.Span{Text: " g", Font: fontSans, Size: 12.5, Weight: 400, Color: ink2},
			)
		})

		if len(day.Meals) == 0 {
			ui.Box(c).Grow(1).Center().Children(func() {
				ui.Text(c, "点选上方预设，或点击「+ 自定义」记入今日第一餐").Font(fontSans).FontSize(13).TextColor(ink3)
			})
			return
		}

		ui.Scroll(c.Key("v3-meal-ledger")).Grow(1).Children(func() {
			var toDelete string
			for i, m := range day.Meals {
				meal := m
				row := ui.Row(c.Key(fmt.Sprintf("v3-meal-%d-%s", i, meal.ID))).
					Padding(12, 2).
					Justify(ui.SpaceBetween).
					AlignItems(ui.Center)
				delAlpha := row.AnimateTo("del", boolToFloat(row.Hovered()), ui.Animation{Duration: 140 * time.Millisecond})

				row.Children(func() {
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Padding(3, 8).Radius(6).Background(colCobaltSoft).Children(func() {
							ui.Text(c, meal.Slot).Font(fontSans).FontSize(11).FontWeight(600).TextColor(colCobalt).SingleLine()
						})
						ui.Text(c, meal.Name).Font(fontSans).FontSize(13.5).FontWeight(500).TextColor(ink1).SingleLine()
						ui.Text(c, meal.LoggedAt).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
					})

					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Textf(c, "%d kcal · %dg", meal.Calories, meal.ProteinG).Font(fontSans).FontSize(13).FontFeatures("tnum").TextColor(ink2).SingleLine()
						del := ui.ButtonBase(c.Key("del-"+meal.ID)).
							Size(24, 24).
							Radius(6).
							Center().
							Opacity(delAlpha).
							Cursor(ui.CursorPointer).
							Label("删除")
						dTone := toneMuted
						if del.Hovered() {
							dTone = toneDanger
						}
						if del.Clicked() {
							toDelete = meal.ID
						}
						del.Children(func() {
							AnimatedKubaiIcon(c.Key("ic"), "trash", 14, dTone, iconAnimOpt{Trigger: del.Hovered()})
						})
					})
				})
				if i < len(day.Meals)-1 {
					FaintHairline(c)
				}
			}
			if toDelete != "" {
				a.deleteMeal(toDelete)
			}
		})
	}).Grow(1).MinHeight(0)
}

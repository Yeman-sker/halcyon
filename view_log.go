package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

func (a *halcyonApp) renderLogView(c *ui.Context) {
	day := a.todayEntry()
	plan := a.store.Plan

	// Top header: 饮食 | 控卡准则  + 自定义
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 16, 0).Children(func() {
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

	// Tier 1: Compact 3-Column Macro Telemetry Glass Bar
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
	GlassCard(c.Key("log-macro-strip"), 14, 22, func() {
		ui.Grid(c).Columns(3).Gap(26).Children(func() {
			mCal := ui.Column(c.Key("log-m-cal")).Gap(7)
			mCal.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "flame", 14.5, toneSlate, iconAnimOpt{Trigger: mCal.Hovered()})
					ui.Text(c, "已摄入热量").Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: formatIntComma(cals), Font: fontSans, Size: 25, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: fmt.Sprintf(" / %d kcal", plan.CalorieTargetMax), Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
				)
				AnimatedProgressTrack(c, "log-bar-cal", float64(cals)/float64(plan.CalorieTargetMax), false, cals > plan.CalorieTargetMax, float64(plan.CalorieFloor)/float64(plan.CalorieTargetMax))
			})

			mRem := ui.Column(c.Key("log-m-rem")).Gap(7)
			mRem.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "sun", 14.5, toneCobalt, iconAnimOpt{Trigger: mRem.Hovered()})
					ui.Text(c, remLbl).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: remVal, Font: fontSans, Size: 25, Weight: 500, Color: remCol, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: " kcal", Font: fontSans, Size: 12, Weight: 400, Color: ink3},
				)
				ui.Textf(c, "营养底线 %d · 已记 %d 餐", plan.CalorieFloor, len(day.Meals)).Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
			})

			mPro := ui.Column(c.Key("log-m-pro")).Gap(7)
			mPro.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					AnimatedKubaiIcon(c.Key("ic"), "egg", 14.5, toneSlate, iconAnimOpt{Trigger: mPro.Hovered()})
					ui.Text(c, "蛋白质").Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink3).SingleLine()
				})
				ui.RichText(c,
					ui.Span{Text: fmt.Sprintf("%d", pro), Font: fontSans, Size: 25, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.7},
					ui.Span{Text: " / 120 g", Font: fontSans, Size: 12, Weight: 400, Color: ink3, Features: "tnum"},
				)
				AnimatedProgressTrack(c, "log-bar-pro", float64(pro)/120.0, true, false, 0)
			})
		})
	}).Margin(0, 0, 14, 0)

	// Tier 2: Equal-Height Frosted Dual Cards ("接下来吃什么" | "备菜清单")
	a.renderMealPlanDualCards(c, a.store.MealPlan)

	// Tier 3: Today's Real-Photo Meal Album Ledger (fills remaining height cleanly)
	a.renderTodayMealAlbum(c, day, plan)
}

func (a *halcyonApp) renderMealPlanDualCards(c *ui.Context, mp *journal.MealPlanHint) {
	ui.Grid(c.Key("log-plan-dual")).
		ColumnTracks(ui.Fr(1.16), ui.Fr(0.84)).
		AlignItems(ui.Stretch).
		Gap(14).
		Margin(0, 0, 14, 0).
		Children(func() {
			// Left Card: What to eat next (接下来吃什么)
			GlassCard(c.Key("log-next-meals-card"), 14, 18, func() {
				hdr := ui.Row(c.Key("next-meals-hdr")).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 10, 0)
				hdr.Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						AnimatedKubaiIcon(c.Key("ic"), "utensils", 14.5, toneCobalt, iconAnimOpt{Trigger: hdr.Hovered()})
						ui.Text(c, "接下来吃什么").Font(fontSans).FontSize(13.5).FontWeight(600).TextColor(ink1).SingleLine()
					})
					rightTag := "Cindy 预告"
					if mp != nil && strings.TrimSpace(mp.Headline) != "" {
						rightTag = truncateRunes(strings.TrimSpace(mp.Headline), 16)
					}
					ui.Text(c, rightTag).Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
				})

				if mp == nil || len(mp.Meals) == 0 {
					ui.Box(c).Grow(1).Center().Children(func() {
						ui.Text(c, "跟 Cindy 聊好下顿吃什么后自动同步").Font(fontSans).FontSize(12).TextColor(ink3)
					})
				} else {
					ui.Scroll(c.Key("next-meals-scroll")).Grow(1).MinHeight(0).Children(func() {
						ui.Column(c).Gap(8).Children(func() {
							for i, pm := range mp.Meals {
								ui.Row(c.Key(fmt.Sprintf("pm-%d", i))).Gap(9).AlignItems(ui.Center).Children(func() {
									ui.Box(c).
										MinWidth(38).
										Padding(2.5, 7).
										Radius(6).
										Background(colCobaltSoft).
										Center().
										Shrink(0).
										Children(func() {
											ui.Text(c, pm.Slot).Font(fontSans).FontSize(10.5).FontWeight(600).TextColor(colCobalt).SingleLine()
										})
									ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
										ui.Text(c, pm.Title).Font(fontSans).FontSize(12.5).FontWeight(500).TextColor(ink1).SingleLine()
										if det := strings.TrimSpace(pm.Detail); det != "" {
											ui.Text(c, det).Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
										}
									})
								})
							}
						})
					})
				}

				ui.Box(c).Height(1).FillWidth().Background(colLineFaint).Margin(8, 0, 6, 0)
				ui.Text(c, mp.EffectiveFootnote()).Font(fontSans).FontSize(10.5).TextColor(ink3).SingleLine()
			}).Height(214)

			// Right Card: Grocery Prep Checklist (备菜清单)
			GlassCard(c.Key("log-grocery-card"), 14, 18, func() {
				boughtCount := 0
				totalCount := 0
				if mp != nil {
					totalCount = len(mp.Groceries)
					for _, g := range mp.Groceries {
						if g.Bought {
							boughtCount++
						}
					}
				}

				hdr := ui.Row(c.Key("grocery-hdr")).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 10, 0)
				hdr.Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						AnimatedKubaiIcon(c.Key("ic"), "circle-check", 14.5, toneSlate, iconAnimOpt{Trigger: hdr.Hovered()})
						ui.Text(c, "备菜清单").Font(fontSans).FontSize(13.5).FontWeight(600).TextColor(ink1).SingleLine()
					})
					if totalCount > 0 {
						ui.Textf(c, "已备 %d / %d", boughtCount, totalCount).Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
					}
				})

				if totalCount == 0 {
					ui.Box(c).Grow(1).Center().Children(func() {
						ui.Text(c, "暂无待买清单").Font(fontSans).FontSize(12).TextColor(ink3)
					})
					return
				}

				ui.Scroll(c.Key("grocery-scroll")).Grow(1).MinHeight(0).Children(func() {
					ui.Column(c).Gap(6).Children(func() {
						for i, item := range mp.Groceries {
							idx := i
							g := item
							row := ui.ButtonBase(c.Key(fmt.Sprintf("groc-%d", idx))).
								FillWidth().
								Padding(4, 6).
								Radius(8).
								Justify(ui.Start).
								AlignItems(ui.Center).
								Gap(9).
								Cursor(ui.CursorPointer)
							bg := ui.Transparent
							if row.Hovered() {
								bg = ui.RGBA(74, 120, 212, 0.05)
							}
							row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))
							if row.Clicked() {
								a.toggleGroceryBought(idx)
							}
							prog := row.AnimateTo("chk", boolToFloat(g.Bought), ui.Snappy)
							row.Children(func() {
								ui.Box(c).Size(15, 15).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
									fill := ui.RGBA(255, 255, 255, 0.85).Mix(colCobalt, prog)
									bdr := colLineStrong.Mix(colCobalt, prog)
									p.Fill(r, fill, 4.5)
									p.Stroke(r, bdr, 4.5, 1.2)
									if prog > 0.05 {
										chk := (&ui.Path{}).
											MoveTo(r.X+3.8, r.Y+7.6).
											LineTo(r.X+6.4, r.Y+10.2).
											LineTo(r.X+11.2, r.Y+5.0)
										p.StrokePath(chk.Trim(0, prog), 1.65, colPureWhite)
									}
								})
								ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
									nameTxt := ui.Text(c, g.Name).Font(fontSans).FontSize(12.5).FontWeight(500).SingleLine()
									if g.Bought {
										nameTxt.TextColor(ink3).Strikethrough()
									} else {
										nameTxt.TextColor(ink1)
									}
									if note := strings.TrimSpace(g.Note); note != "" {
										noteCol := ink3
										if g.Bought {
											noteCol = ink4
										}
										ui.Text(c, note).Font(fontSans).FontSize(10.5).TextColor(noteCol).SingleLine()
									}
								})
							})
						}
					})
				})
			}).Height(214)
		})
}

func (a *halcyonApp) renderTodayMealAlbum(c *ui.Context, day *journal.DayEntry, plan journal.PlanConfig) {
	GlassCard(c.Key("log-today-album"), 16, 20, func() {
		ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Margin(0, 0, 8, 0).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "今日记录").Font(fontSans).FontSize(14).FontWeight(600).TextColor(ink1).SingleLine()
				if len(day.Meals) > 0 {
					ui.Text(c, "点选餐食查看实拍与详情").Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
				}
			})
			ui.RichText(c,
				ui.Span{Text: fmt.Sprintf("%d", day.TotalCalories()), Font: fontSans, Size: 12.5, Weight: 600, Color: ink1, Features: "tnum"},
				ui.Span{Text: fmt.Sprintf(" / %d kcal · ", plan.CalorieTargetMax), Font: fontSans, Size: 12.5, Weight: 400, Color: ink2, Features: "tnum"},
				ui.Span{Text: fmt.Sprintf("%d", day.TotalProtein()), Font: fontSans, Size: 12.5, Weight: 600, Color: colCobalt, Features: "tnum"},
				ui.Span{Text: " g", Font: fontSans, Size: 12.5, Weight: 400, Color: ink2},
			)
		})

		if len(day.Meals) == 0 {
			ui.Box(c).Grow(1).Center().Children(func() {
				ui.Text(c, "点击右上「+ 自定义」记餐，或直接把餐照发给 Cindy 自动入账").Font(fontSans).FontSize(12.5).TextColor(ink3)
			})
			return
		}

		ui.Scroll(c.Key("v3-meal-ledger")).Grow(1).Children(func() {
			var toDelete string
			for i, m := range day.Meals {
				meal := m
				row := ui.Row(c.Key(fmt.Sprintf("v3-meal-%d-%s", i, meal.ID))).
					AlignItems(ui.Center).
					Gap(6).
					Padding(2, 0)

				rowHover := row.Hovered()
				delAlpha := row.AnimateTo("del", boolToFloat(rowHover), ui.Animation{Duration: 140 * time.Millisecond})

				row.Children(func() {
					// Primary clickable row body -> opens slide-over Meal Detail gallery drawer
					openBtn := ui.ButtonBase(c.Key("open-meal-"+meal.ID)).
						Grow(1).
						MinWidth(0).
						Padding(8, 8).
						Radius(10).
						Justify(ui.SpaceBetween).
						AlignItems(ui.Center).
						Cursor(ui.CursorPointer)
					btnBg := ui.Transparent
					if openBtn.Hovered() {
						btnBg = ui.RGBA(74, 120, 212, 0.055)
					}
					openBtn.Background(openBtn.AnimateColor("bg", btnBg, ui.Animation{Duration: 130 * time.Millisecond}))
					if openBtn.Clicked() {
						a.openMealDetail(meal.ID)
					}

					openBtn.Children(func() {
						// Left: optional rounded photo thumbnail + Slot pill + Meal Name & time
						ui.Row(c).Gap(10).AlignItems(ui.Center).Grow(1).MinWidth(0).Children(func() {
							if len(meal.Photos) > 0 {
								if bm, _, _, ok := loadMealPhotoBitmap(a.journalPath, meal.Photos[0], photoThumb); ok {
									thumbWrap := ui.Box(c.Key("th-"+meal.ID)).
										Size(36, 36).
										Radius(8).
										Border(1, colLineStrong).
										Shrink(0).
										Clip()
									thumbWrap.Children(func() {
										ui.Image(c, bm).Size(36, 36).Radius(8)
										if len(meal.Photos) > 1 {
											ui.Box(c).
												Absolute().
												Right(2).
												Bottom(2).
												Padding(1, 4).
												Radius(999).
												Background(ui.RGBA(25, 28, 36, 0.62)).
												Children(func() {
													ui.Textf(c, "%d", len(meal.Photos)).Font(fontSans).FontSize(9).FontWeight(600).FontFeatures("tnum").TextColor(colPureWhite).SingleLine()
												})
										}
									})
								}
							}

							ui.Box(c).Padding(3, 8).Radius(6).Background(colCobaltSoft).Shrink(0).Children(func() {
								ui.Text(c, meal.Slot).Font(fontSans).FontSize(11).FontWeight(600).TextColor(colCobalt).SingleLine()
							})

							ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
								ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
									ui.Text(c, meal.Name).Font(fontSans).FontSize(13.5).FontWeight(500).TextColor(ink1).SingleLine()
									ui.Text(c, meal.LoggedAt).Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
								})
								if note := strings.TrimSpace(meal.Note); note != "" {
									ui.Text(c, truncateRunes(note, 34)).Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
								}
							})
						})

						// Right: optional photo count badge + calories & protein
						ui.Row(c).Gap(8).AlignItems(ui.Center).Shrink(0).Children(func() {
							if len(meal.Photos) > 1 {
								ui.Box(c).Padding(2, 6).Radius(999).Background(ui.RGBA(74, 120, 212, 0.09)).Children(func() {
									ui.Textf(c, "%d 张", len(meal.Photos)).Font(fontSans).FontSize(10.5).FontWeight(500).FontFeatures("tnum").TextColor(colCobalt).SingleLine()
								})
							}
							ui.Textf(c, "%d kcal · %dg", meal.Calories, meal.ProteinG).Font(fontSans).FontSize(13).FontFeatures("tnum").TextColor(ink2).SingleLine()
						})
					})

					// Sibling delete button (never triggers opening meal detail)
					del := ui.ButtonBase(c.Key("del-"+meal.ID)).
						Size(24, 24).
						Radius(6).
						Center().
						Shrink(0).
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

package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *halcyonApp) renderTrendsView(c *ui.Context) {
	recent := a.healthSnap.Recent(7)
	unit, _, _, _ := a.activeMetric.meta()

	// Top header: 七日节律 | sliding metric tabs (步数 / 能量 / 距离 / 爬楼)
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 20, 0).Children(func() {
		ui.Text(c, "七日节律").Font(fontSans).FontSize(24).FontWeight(500).LetterSpacing(-0.5).TextColor(ink1).SingleLine()
		mIdx := int(a.activeMetric)
		if SmoothSeg(c, "trend-metric-seg", &mIdx, 48, false, "步数", "能量", "距离", "爬楼") {
			a.activeMetric = trendMetric(mIdx)
			a.hoverTrendBar = -1
		}
	})

	// Summary stats + interactive glacier-blue bar & smooth spline chart card
	var sum, peak float64
	peakDate := "—"
	for _, d := range recent {
		v := a.activeMetric.valueOf(d)
		sum += v
		if v > peak {
			peak = v
			if len(d.Date) >= 10 {
				peakDate = d.Date[5:]
			} else {
				peakDate = d.Date
			}
		}
	}
	avg := 0.0
	if len(recent) > 0 {
		avg = sum / float64(len(recent))
	}

	GlassCard(c, 22, 28, func() {
		ui.Row(c).Gap(48).Margin(0, 0, 18, 0).Children(func() {
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, "日均").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
				ui.RichText(c,
					ui.Span{Text: a.activeMetric.formatNum(avg), Font: fontSans, Size: 30, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.8},
					ui.Span{Text: " " + unit, Font: fontSans, Size: 13, Weight: 400, Color: ink3},
				)
			})
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, "累计").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
				ui.RichText(c,
					ui.Span{Text: a.activeMetric.formatNum(sum), Font: fontSans, Size: 30, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.8},
					ui.Span{Text: " " + unit, Font: fontSans, Size: 13, Weight: 400, Color: ink3},
				)
			})
			ui.Column(c).Gap(3).Children(func() {
				ui.Text(c, "峰值").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
				ui.RichText(c,
					ui.Span{Text: a.activeMetric.formatNum(peak), Font: fontSans, Size: 30, Weight: 500, Color: colCobalt, Features: "tnum", LetterSpacing: -0.8},
					ui.Span{Text: " " + peakDate, Font: fontSans, Size: 13, Weight: 400, Color: ink3, Features: "tnum"},
				)
			})
		})

		trendChartV3(c, recent, a.activeMetric, &a.hoverTrendBar)
	}).Grow(1).MinHeight(0).Margin(0, 0, 16, 0)

	// Collapsible "每日明细" disclosure glass card (default collapsed, smooth height expand)
	GlassCard(c.Key("trends-disclosure-card"), 0, 0, func() {
		toggle := ui.ButtonBase(c.Key("toggle-details-btn")).
			Padding(13, 18).
			Justify(ui.SpaceBetween).
			AlignItems(ui.Center).
			Cursor(ui.CursorPointer)
		if toggle.Clicked() {
			a.detailsOpen = !a.detailsOpen
		}
		toggle.Children(func() {
			ui.Text(c, "每日明细").Font(fontSans).FontSize(13).FontWeight(500).TextColor(ink1).SingleLine()
			lbl := "展开"
			targetRot := float32(0)
			if a.detailsOpen {
				lbl = "收起"
				targetRot = 180
			}
			chevTone := toneMuted
			if toggle.Hovered() {
				chevTone = toneCobalt
			}
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, lbl).Font(fontSans).FontSize(12).TextColor(ink3).SingleLine()
				chev := AnimatedKubaiIcon(c.Key("details-chev"), "chevron-down", 13.5, chevTone, iconAnimOpt{Trigger: toggle.Hovered()})
				rot := chev.AnimateTo("rot", targetRot, ui.Animation{
					Duration: 220 * time.Millisecond,
					Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
				})
				chev.Rotate(rot)
			})
		})

		if a.detailsOpen && len(recent) > 0 {
			ui.Column(c.Key("details-table-wrap")).
				Padding(0, 18, 14, 18).
				Transition(ui.ElementTransition{Height: true, Animation: &ui.Snappy}).
				Children(func() {
					ui.Grid(c).ColumnTracks(ui.Fr(0.9), ui.Fr(1), ui.Fr(1), ui.Fr(0.9), ui.Fr(0.7)).
						Padding(6, 6, 8, 6).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Children(func() {
						for _, h := range []string{"日期", "步数", "距离", "能量", "爬楼"} {
							ui.Text(c, h).Font(fontSans).FontSize(11).FontWeight(500).TextColor(ink3).SingleLine()
						}
					})
					for i := len(recent) - 1; i >= 0; i-- {
						d := recent[i]
						dateShort := d.Date
						if len(dateShort) >= 10 {
							dateShort = dateShort[5:]
						}
						highlight := d.Steps >= 8500 || d.ActiveCalories >= 300
						dCol, dWt := ink2, 400
						eCol, eWt := ink2, 400
						if highlight {
							dCol, dWt = ink1, 500
							eCol, eWt = colCobalt, 600
						}
						ui.Grid(c).ColumnTracks(ui.Fr(0.9), ui.Fr(1), ui.Fr(1), ui.Fr(0.9), ui.Fr(0.7)).
							Padding(8, 6).AlignItems(ui.Center).Children(func() {
							ui.Text(c, dateShort).Font(fontSans).FontSize(12.5).FontWeight(dWt).FontFeatures("tnum").TextColor(dCol).SingleLine()
							ui.Text(c, formatIntComma(d.Steps)).Font(fontSans).FontSize(12.5).FontFeatures("tnum").TextColor(ink2).SingleLine()
							ui.Textf(c, "%.2f km", d.DistanceKm).Font(fontSans).FontSize(12.5).FontFeatures("tnum").TextColor(ink2).SingleLine()
							ui.Textf(c, "%.0f", d.ActiveCalories).Font(fontSans).FontSize(12.5).FontWeight(eWt).FontFeatures("tnum").TextColor(eCol).SingleLine()
							ui.Textf(c, "%d", d.FlightsClimbed).Font(fontSans).FontSize(12.5).FontFeatures("tnum").TextColor(ink2).SingleLine()
						})
						if i > 0 {
							FaintHairline(c)
						}
					}
				})
		}
	})
}

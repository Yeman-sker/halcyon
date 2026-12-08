package main

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/health"
	"halcyon/internal/journal"
)

type trendMetric int

const (
	metricSteps trendMetric = iota
	metricActiveCal
	metricDistance
	metricFlights
)

func (m trendMetric) meta() (unit string, target float64, targetLabel string, maxScale float64) {
	switch m {
	case metricActiveCal:
		return "kcal", 500, "500 kcal", 600
	case metricDistance:
		return "km", 7.0, "7 km", 16
	case metricFlights:
		return "层", 10, "10 层", 20
	default:
		return "步", 10000, "10,000 步", 24000
	}
}

func (m trendMetric) valueOf(d health.DaySummary) float64 {
	switch m {
	case metricActiveCal:
		return d.ActiveCalories
	case metricDistance:
		return d.DistanceKm
	case metricFlights:
		return float64(d.FlightsClimbed)
	default:
		return float64(d.Steps)
	}
}

func (m trendMetric) formatNum(v float64) string {
	if m == metricDistance {
		return fmt.Sprintf("%.2f", v)
	}
	return formatIntComma(int(math.Round(v)))
}

func (m trendMetric) formatWithUnit(v float64) string {
	u, _, _, _ := m.meta()
	return m.formatNum(v) + " " + u
}

// trendChartV3 renders the v3 glacier-blue bar + smooth cubic spline area chart
// with animated metric transitions and live hover readout pill following any bar.
func trendChartV3(c *ui.Context, days []health.DaySummary, metric trendMetric, hoverIdx *int) {
	if len(days) == 0 {
		ui.Box(c).Height(250).Center().Children(func() {
			ui.Text(c, "暂无可绘制的七日健康数据").Font(fontSans).FontSize(13).TextColor(ink3)
		})
		return
	}

	_, target, targetLabel, maxVal := metric.meta()
	vals := make([]float64, len(days))
	for i, d := range days {
		vals[i] = metric.valueOf(d)
		if vals[i]*1.15 > maxVal {
			maxVal = math.Ceil(vals[i]*1.15/100) * 100
		}
	}
	if maxVal <= 0 {
		maxVal = 10
	}

	chartBox := ui.Box(c.Key("trend-chart-v3")).Grow(1).MinHeight(240).FillWidth()

	// Track pointer hover over any day column smoothly.
	const (
		padL float32 = 40
		padR float32 = 16
		padT float32 = 24
		padB float32 = 28
	)
	if px, _, over := chartBox.PointerPosition(); over {
		bounds := chartBox.Bounds()
		plotW := bounds.W - padL - padR
		if plotW > 0 && px >= padL && px <= bounds.W-padR {
			idx := int((px - padL) / (plotW / float32(len(days))))
			if idx < 0 {
				idx = 0
			}
			if idx >= len(days) {
				idx = len(days) - 1
			}
			*hoverIdx = idx
		} else {
			*hoverIdx = -1
		}
	} else {
		*hoverIdx = -1
	}

	// Animate each bar's normalized height (0..1) smoothly when switching metrics.
	animFracs := make([]float32, len(days))
	for i, v := range vals {
		f := float32(v / maxVal)
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		animFracs[i] = chartBox.AnimateTo(fmt.Sprintf("b%d", i), f, ui.Animation{
			Duration: 280 * time.Millisecond,
			Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
		})
	}
	animTargetFrac := chartBox.AnimateTo("tgt", float32(target/maxVal), ui.Smooth)

	activeCol := len(days) - 1
	isHovering := *hoverIdx >= 0 && *hoverIdx < len(days)
	if isHovering {
		activeCol = *hoverIdx
	}
	animPillIdx := chartBox.AnimateTo("pill-i", float32(activeCol), ui.Snappy)
	animPillFrac := chartBox.AnimateTo("pill-f", animFracs[activeCol], ui.Snappy)

	chartBox.Draw(func(p *ui.Painter, r ui.Rect) {
		pW := r.W - padL - padR
		pH := r.H - padT - padB
		if pW <= 20 || pH <= 20 {
			return
		}
		yOf := func(frac float32) float32 {
			return r.Y + padT + pH - frac*pH
		}

		// 5 horizontal hairline grid lines + left tick labels
		for i := 0; i <= 4; i++ {
			frac := float32(i) / 4.0
			y := yOf(frac)
			p.Line(r.X+padL, y, r.X+r.W-padR, y, 1, ui.RGBA(25, 28, 36, 0.055))
			gv := maxVal * float64(i) / 4.0
			var gl string
			if metric == metricSteps {
				if gv == 0 {
					gl = "0"
				} else {
					gl = fmt.Sprintf("%.0fk", gv/1000)
				}
			} else {
				gl = fmt.Sprintf("%.0f", gv)
			}
			sp := ui.Span{Text: gl, Size: 10.5, Color: ink3, Font: fontSans, Features: "tnum"}
			tw, th := p.MeasureText(0, sp)
			p.RichText(r.X+padL-8-tw, y-th/2, 0, sp)
		}

		// Dashed cobalt target reference line
		ty := yOf(animTargetFrac)
		if ty >= r.Y+padT && ty <= r.Y+padT+pH {
			dash := (&ui.Path{}).MoveTo(r.X+padL, ty).LineTo(r.X+r.W-padR, ty).Dash(0, 4, 4)
			p.StrokePath(dash, 1, ui.RGBA(59, 110, 214, 0.40))
			tLbl := ui.Span{Text: targetLabel, Size: 10.5, Weight: 500, Color: colCobalt, Font: fontSans}
			_, th := p.MeasureText(0, tLbl)
			p.RichText(r.X+padL+4, ty-th-4, 0, tLbl)
		}

		// Bars + center points for smooth Bezier curve
		step := pW / float32(len(days))
		barW := min(step*0.42, 42)
		pts := make([][2]float32, len(days))

		for i, d := range days {
			cx := r.X + padL + step*float32(i) + step/2
			y := yOf(animFracs[i])
			bh := max(4, (r.Y+padT+pH)-y)
			barRect := ui.Rect{X: cx - barW/2, Y: y, W: barW, H: bh}

			hitTarget := vals[i] >= target
			isToday := i == len(days)-1
			isActive := i == activeCol

			switch {
			case hitTarget:
				p.FillGradient(barRect, ui.LinearGradient{
					From:  ui.RGBA(59, 110, 214, 0.88),
					To:    ui.RGBA(118, 164, 244, 0.68),
					Angle: 180,
				}, 7.5)
			case isActive || isToday:
				p.Fill(barRect, ui.RGBA(77, 122, 214, 0.56), 7.5)
				p.Stroke(barRect, ui.RGBA(77, 122, 214, 0.85), 7.5, 1.2)
			default:
				p.Fill(barRect, ui.RGBA(77, 122, 214, 0.16), 7.5)
			}

			// X-axis label ("今日" for latest day)
			lbl := d.Date
			if len(lbl) >= 10 {
				lbl = lbl[5:]
			}
			if isToday {
				lbl = "今日"
			}
			lCol := ink3
			lWt := 400
			if isToday || isActive {
				lCol = ink1
				lWt = 600
			}
			xSpan := ui.Span{Text: lbl, Size: 11, Weight: lWt, Color: lCol, Font: fontSans, Features: "tnum"}
			lw, _ := p.MeasureText(0, xSpan)
			p.RichText(cx-lw/2, r.Y+r.H-18, 0, xSpan)

			pts[i] = [2]float32{cx, y}
		}

		// Smooth cubic Bezier spline + soft glacial blue area wash
		if len(pts) >= 2 {
			var line ui.Path
			var area ui.Path
			line.MoveTo(pts[0][0], pts[0][1])
			area.MoveTo(pts[0][0], r.Y+padT+pH)
			area.LineTo(pts[0][0], pts[0][1])
			for i := 1; i < len(pts); i++ {
				mx := (pts[i-1][0] + pts[i][0]) / 2
				line.CubeTo(mx, pts[i-1][1], mx, pts[i][1], pts[i][0], pts[i][1])
				area.CubeTo(mx, pts[i-1][1], mx, pts[i][1], pts[i][0], pts[i][1])
			}
			area.LineTo(pts[len(pts)-1][0], r.Y+padT+pH)
			area.Close()

			p.FillPathGradient(&area, ui.LinearGradient{
				From:  ui.RGBA(59, 110, 214, 0.18),
				To:    ui.RGBA(59, 110, 214, 0.01),
				Angle: 180,
			})
			p.StrokePath(&line, 2.0, colCobalt)
		}

		// Smoothly gliding white glass floating value capsule
		pillCX := r.X + padL + step*animPillIdx + step/2
		pillTopY := max(r.Y+4, yOf(animPillFrac)-30)
		pillText := metric.formatWithUnit(vals[activeCol])
		if isHovering && activeCol != len(days)-1 && len(days[activeCol].Date) >= 10 {
			pillText = days[activeCol].Date[5:] + " · " + pillText
		}
		pSpan := ui.Span{Text: pillText, Size: 11, Weight: 600, Color: colAccentDeep, Font: fontSans, Features: "tnum"}
		pw, ph := p.MeasureText(0, pSpan)
		boxW := pw + 20
		boxH := float32(23)
		boxX := pillCX - boxW/2
		if boxX < r.X+padL {
			boxX = r.X + padL
		}
		if boxX+boxW > r.X+r.W-padR {
			boxX = r.X + r.W - padR - boxW
		}
		pillRect := ui.Rect{X: boxX, Y: pillTopY, W: boxW, H: boxH}
		p.Fill(pillRect, ui.RGBA(255, 255, 255, 0.94), boxH/2)
		p.Stroke(pillRect, colCobaltBorder, boxH/2, 1)
		p.RichText(pillRect.X+(boxW-pw)/2, pillRect.Y+(boxH-ph)/2, 0, pSpan)
	})
}

// weightChartV3 renders the v3 Sprint full-width Monday fasting weight curve
// matching `v3-4-sprint.png`.
func weightChartV3(c *ui.Context, plan journal.PlanConfig, checkins []journal.WeeklyCheckin) {
	box := ui.Box(c.Key("weight-chart-v3")).Grow(1).MinHeight(300).FillWidth()
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		const (
			padL float32 = 40
			padR float32 = 20
			padT float32 = 22
			padB float32 = 30
		)
		pW := r.W - padL - padR
		pH := r.H - padT - padB
		if pW <= 20 || pH <= 20 {
			return
		}

		// Scale Y-axis evenly in 2 kg steps around the plan (default 72–86 kg
		// for the 84.0 → 74–76 kg profile) so start point, Phase-2 unlock line,
		// and target band breathe cleanly without clipping.
		minKg := math.Floor((plan.TargetMinKg-2.0)/2.0) * 2.0
		maxKg := math.Ceil((plan.InitialWeightKg+2.0)/2.0) * 2.0
		if maxKg-minKg < 10 {
			minKg = 72.0
			maxKg = 86.0
		}
		for _, ck := range checkins {
			if ck.WeightKg > 0 && ck.WeightKg < minKg+1 {
				minKg = math.Floor((ck.WeightKg-1)/2.0) * 2.0
			}
			if ck.WeightKg > maxKg-1 {
				maxKg = math.Ceil((ck.WeightKg+1)/2.0) * 2.0
			}
		}
		yOf := func(kg float64) float32 {
			f := (kg - minKg) / (maxKg - minKg)
			return r.Y + padT + pH - float32(f)*pH
		}

		// Horizontal hairline grid (every 2 kg)
		for kg := minKg; kg <= maxKg+0.01; kg += 2 {
			y := yOf(kg)
			p.Line(r.X+padL, y, r.X+r.W-padR, y, 1, ui.RGBA(25, 28, 36, 0.055))
			sp := ui.Span{Text: fmt.Sprintf("%.0f", kg), Size: 10.5, Color: ink3, Font: fontSans, Features: "tnum"}
			tw, th := p.MeasureText(0, sp)
			p.RichText(r.X+padL-8-tw, y-th/2, 0, sp)
		}

		// Target weight soft cobalt sanctuary band (e.g. 74–76 kg)
		yHi := yOf(plan.TargetMaxKg)
		yLo := yOf(plan.TargetMinKg)
		if yLo > yHi {
			p.Fill(ui.Rect{X: r.X + padL, Y: yHi, W: pW, H: yLo - yHi}, colCobaltSoft, 5)
			dashHi := (&ui.Path{}).MoveTo(r.X+padL, yHi).LineTo(r.X+r.W-padR, yHi).Dash(0, 4, 4)
			p.StrokePath(dashHi, 1, colCobaltLine)
			lbl := ui.Span{Text: fmt.Sprintf("%.0f–%.0f kg 目标带", plan.TargetMinKg, plan.TargetMaxKg), Size: 11, Weight: 500, Color: colCobalt, Font: fontSans}
			lw, lh := p.MeasureText(0, lbl)
			p.RichText(r.X+r.W-padR-lw-8, yLo-lh-6, 0, lbl)
		}

		// Warm amber Phase-2 threshold dashed line (Initial − 5 kg, e.g. 79 kg)
		phase2Kg := plan.Phase2ThresholdKg()
		yP2 := yOf(phase2Kg)
		if yP2 >= r.Y+padT && yP2 <= r.Y+padT+pH {
			dashP2 := (&ui.Path{}).MoveTo(r.X+padL, yP2).LineTo(r.X+r.W-padR, yP2).Dash(0, 4, 4)
			p.StrokePath(dashP2, 1, colAmberLine)
			lblP2 := ui.Span{Text: fmt.Sprintf("%.0f kg", phase2Kg), Size: 11, Weight: 500, Color: colAmber, Font: fontSans, Features: "tnum"}
			_, lh := p.MeasureText(0, lblP2)
			p.RichText(r.X+padL+6, yP2-lh-5, 0, lblP2)
		}

		// Ideal faint dashed reference trajectory (Initial -> target midpoint across 8 weeks)
		x0 := r.X + padL + 42
		xE := r.X + r.W - padR - 30
		ideal := (&ui.Path{}).MoveTo(x0, yOf(plan.InitialWeightKg)).LineTo(xE, yOf((plan.TargetMinKg+plan.TargetMaxKg)/2)).Dash(0, 3, 6)
		p.StrokePath(ideal, 1.4, ui.RGBA(25, 28, 36, 0.14))

		// Plotted check-in trajectory
		if len(checkins) > 0 {
			pts := make([][2]float32, len(checkins))
			totalWeeks := float32(8)
			for i, ck := range checkins {
				wk := float32(i)
				if ck.Week > 0 {
					wk = float32(ck.Week)
				}
				if wk > totalWeeks {
					wk = totalWeeks
				}
				pts[i] = [2]float32{x0 + (wk/totalWeeks)*(xE-x0), yOf(ck.WeightKg)}
			}
			if len(pts) > 1 {
				var path ui.Path
				path.MoveTo(pts[0][0], pts[0][1])
				for i := 1; i < len(pts); i++ {
					path.LineTo(pts[i][0], pts[i][1])
				}
				p.StrokePath(&path, 2.2, colCobalt)
			}
			for i, ck := range checkins {
				px, py := pts[i][0], pts[i][1]
				dot := (&ui.Path{}).Circle(px, py, 5.5)
				p.FillPath(dot, colPureWhite)
				p.StrokePath(dot, 2.4, colCobalt)

				vSpan := ui.Span{Text: fmt.Sprintf("%.1f", ck.WeightKg), Size: 12, Weight: 600, Color: ink1, Font: fontSans, Features: "tnum"}
				vw, vh := p.MeasureText(0, vSpan)
				p.RichText(px-vw/2, py-vh-9, 0, vSpan)

				wkLbl := "初始"
				if ck.Week > 0 {
					wkLbl = fmt.Sprintf("第 %d 周", ck.Week)
				}
				wSpan := ui.Span{Text: wkLbl, Size: 11, Color: ink3, Font: fontSans}
				ww, _ := p.MeasureText(0, wSpan)
				p.RichText(px-ww/2, r.Y+r.H-18, 0, wSpan)
			}
		}

		// Rightmost "第 8 周" marker
		endSpan := ui.Span{Text: "第 8 周", Size: 11, Color: ink3, Font: fontSans}
		ew, _ := p.MeasureText(0, endSpan)
		p.RichText(xE-ew/2, r.Y+r.H-18, 0, endSpan)
	})
}

func formatIntComma(n int) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, ',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		out = append(out, s[i:i+3]...)
		if i+3 < len(s) {
			out = append(out, ',')
		}
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

func (a *halcyonApp) renderSprintView(c *ui.Context) {
	day := a.todayEntry()
	plan := a.store.Plan
	sprint := journal.ComputeSprint(a.today, plan, a.store.WeeklyCheckins, day.LegStatus)

	// Top header: 六十日冲刺 | 阶段说明  + 记体重
	ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 20, 0).Children(func() {
		ui.Text(c, "六十日冲刺").Font(fontSans).FontSize(24).FontWeight(500).LetterSpacing(-0.5).TextColor(ink1).SingleLine()
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			if LinkButtonWithIcon(c.Key("open-stage-rules"), "阶段说明", "info", ink3, true).Clicked() {
				a.openDrawer(drawerStageRules)
			}
			if GlazeButtonWithIcon(c.Key("open-weight-entry"), "plus", "记体重").Clicked() {
				a.openDrawer(drawerWeightEntry)
			}
		})
	})

	// 4 Sculptural Sprint Numbers (30pt Medium matching desktop hierarchy)
	ui.Row(c).Gap(52).Padding(2, 0, 22, 0).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Margin(0, 0, 20, 0).Children(func() {
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "当前").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
			ui.RichText(c,
				ui.Span{Text: fmt.Sprintf("%.1f", sprint.CurrentWeight), Font: fontSans, Size: 30, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.8},
				ui.Span{Text: " kg", Font: fontSans, Size: 13, Weight: 400, Color: ink3},
			)
		})
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "目标").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
			ui.RichText(c,
				ui.Span{Text: fmt.Sprintf("%.0f–%.0f", plan.TargetMinKg, plan.TargetMaxKg), Font: fontSans, Size: 30, Weight: 500, Color: colCobalt, Features: "tnum", LetterSpacing: -0.8},
				ui.Span{Text: " kg", Font: fontSans, Size: 13, Weight: 400, Color: ink3},
			)
		})
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "剩余").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
			ui.RichText(c,
				ui.Span{Text: fmt.Sprintf("%d", sprint.RemainingDays), Font: fontSans, Size: 30, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.8},
				ui.Span{Text: " 天", Font: fontSans, Size: 13, Weight: 400, Color: ink3},
			)
		})
		ui.Column(c).Gap(3).Children(func() {
			ui.Text(c, "BMI").Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
			ui.Textf(c, "%.1f", sprint.BMI).Font(fontSans).FontSize(30).FontWeight(500).FontFeatures("tnum").LetterSpacing(-0.8).TextColor(ink1).SingleLine()
		})
	})

	// Full-Width Weight Curve Frosted Glass Card
	GlassCard(c, 22, 26, func() {
		hdr := ui.Row(c.Key("sprint-curve-hdr")).Justify(ui.SpaceBetween).AlignItems(ui.Center).Margin(0, 0, 12, 0)
		hdr.Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				AnimatedKubaiIcon(c.Key("ic"), "weight-scale", 15, toneSlate, iconAnimOpt{Trigger: hdr.Hovered()})
				ui.Text(c, "周一空腹曲线").Font(fontSans).FontSize(14).FontWeight(600).TextColor(ink1).SingleLine()
			})
			ui.Textf(c, "%.0f kg 解锁二阶段", plan.Phase2ThresholdKg()).Font(fontSans).FontSize(11.5).TextColor(ink3).SingleLine()
		})
		weightChartV3(c, plan, a.store.WeeklyCheckins)
	}).Grow(1).MinHeight(0).Margin(0, 0, 16, 0)

	// Minimal footer line with latest milestone & drawer trigger
	latestTxt := fmt.Sprintf("初始 · %s · %.1f kg", plan.StartDate, plan.InitialWeightKg)
	if n := len(a.store.WeeklyCheckins); n > 0 {
		ck := a.store.WeeklyCheckins[n-1]
		wk := "初始"
		if ck.Week > 0 {
			wk = fmt.Sprintf("第 %d 周", ck.Week)
		}
		latestTxt = fmt.Sprintf("%s · %s · %.1f kg", wk, ck.Date, ck.WeightKg)
	}
	ui.Row(c).Padding(0, 4).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
		ui.Text(c, latestTxt).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
		if LinkButtonWithIcon(c.Key("open-all-milestones"), "全部里程碑", "arrow-up-right", ink3, true).Clicked() {
			a.openDrawer(drawerWeightEntry)
		}
	})
}

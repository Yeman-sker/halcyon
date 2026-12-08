package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
)

// GlassCard renders a frosted ivory-glass card matching v3 `.card`.
func GlassCard(c *ui.Context, padY, padX float32, children func()) ui.Element {
	return ui.Column(c).
		Radius(radiusCard).
		Padding(padY, padX).
		Border(1, colLine).
		Shadow(0, 12, 28, -16, colShadowCard).
		InsetShadow(0, 1, 0, 0, colInnerHL).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawFrostedSurface(p, r, radiusCard, colGlass, 18, 0.005)
		}).
		Children(children)
}

// Hairline renders a crisp 1px horizontal divider.
func Hairline(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().Background(colLine)
}

// FaintHairline renders an ultra-soft table/list row separator.
func FaintHairline(c *ui.Context) ui.Element {
	return ui.Box(c).Height(1).FillWidth().Background(colLineFaint)
}

// GlazeButton renders the v3 primary glacier-blue frosted porcelain button
// (ZERO harsh black blocks).
func GlazeButton(c *ui.Context, label string) ui.Element {
	return GlazeButtonWithIcon(c, "", label)
}

// GlazeButtonWithIcon renders the primary glacier-blue button with an optional
// leading Kubai Duotone icon in porcelain white on glaze.
func GlazeButtonWithIcon(c *ui.Context, iconName, label string) ui.Element {
	b := ui.ButtonBase(c).
		Padding(7, 14).
		Radius(radiusBtn).
		Border(1, ui.RGBA(74, 120, 212, 0.28)).
		Shadow(0, 3, 10, -4, colAccentShadow).
		InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.28)).
		Cursor(ui.CursorPointer).
		Gap(6).
		Center()

	topC, botC := colAccentTop, colAccentBot
	if b.Hovered() {
		topC = colAccentHover
		botC = colAccentDeep
	}
	b.LinearGradient(ui.LinearGradient{
		From:  topC,
		To:    botC,
		Angle: 180,
	})

	pose := ui.Pose{}
	if b.Pressed() {
		pose = ui.Pose{Scale: 0.975}
	} else if b.Hovered() {
		pose = ui.Pose{Y: -0.5}
	}
	b.AnimatePose(pose, ui.Snappy)

	b.Children(func() {
		if iconName != "" {
			sz := float32(13.5)
			if iconName == "plus" || iconName == "minus" {
				sz = 12.5
			}
			AnimatedKubaiIcon(c.Key("ic"), iconName, sz, toneOnGlaze, iconAnimOpt{Trigger: b.Hovered()})
		}
		ui.Text(c, label).Font(fontSans).FontSize(12).FontWeight(500).TextColor(ui.Hex("#FBFBFD")).SingleLine()
	})
	return b
}

// SoftCobaltButton renders the translucent ice-blue capsule/button.
func SoftCobaltButton(c *ui.Context, label string) ui.Element {
	return SoftCobaltButtonWithIcon(c, "", label)
}

// SoftCobaltButtonWithIcon renders the soft ice-blue button with an optional
// leading Kubai Duotone icon in glacier cobalt.
func SoftCobaltButtonWithIcon(c *ui.Context, iconName, label string) ui.Element {
	b := ui.ButtonBase(c).
		Padding(6, 12).
		Radius(radiusBtn).
		Border(1, colCobaltBorder).
		Cursor(ui.CursorPointer).
		Gap(5).
		Center()

	bg := colCobaltTint
	if b.Hovered() {
		bg = colCobaltHover
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))

	pose := ui.Pose{}
	if b.Pressed() {
		pose = ui.Pose{Scale: 0.97}
	}
	b.AnimatePose(pose, ui.Snappy)

	b.Children(func() {
		if iconName != "" {
			AnimatedKubaiIcon(c.Key("ic"), iconName, 13.5, toneCobalt, iconAnimOpt{Trigger: b.Hovered()})
		}
		ui.Text(c, label).Font(fontSans).FontSize(12).FontWeight(500).TextColor(colAccentDeep).SingleLine()
	})
	return b
}

// GhostButton renders a frosted translucent ivory secondary button.
func GhostButton(c *ui.Context, label string) ui.Element {
	return GhostButtonWithIcon(c, "", label, toneSlate)
}

// GhostButtonWithIcon renders a frosted ivory button with a leading Kubai Duotone icon.
func GhostButtonWithIcon(c *ui.Context, iconName, label string, tone iconTone) ui.Element {
	b := ui.ButtonBase(c).
		Padding(6, 12).
		Radius(radiusBtn).
		Border(1, colLineStrong).
		Cursor(ui.CursorPointer).
		Gap(5).
		Center()

	bg := ui.RGBA(255, 255, 255, 0.66)
	if b.Hovered() {
		bg = colPureWhite
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))

	pose := ui.Pose{}
	if b.Pressed() {
		pose = ui.Pose{Scale: 0.975}
	}
	b.AnimatePose(pose, ui.Snappy)

	b.Children(func() {
		if iconName != "" {
			AnimatedKubaiIcon(c.Key("ic"), iconName, 13.5, tone, iconAnimOpt{Trigger: b.Hovered()})
		}
		ui.Text(c, label).Font(fontSans).FontSize(12).FontWeight(500).TextColor(ink1).SingleLine()
	})
	return b
}

// MiniStepButton renders borderless, whisper-soft (− / +) inline hydration
// steppers with unframed Kubai minus/plus icons (no double-nested frames).
func MiniStepButton(c *ui.Context, iconName, a11yLabel string, filled bool) ui.Element {
	b := ui.ButtonBase(c).
		Size(22, 22).
		Radius(7).
		Cursor(ui.CursorPointer).
		Center().
		Label(a11yLabel)

	var bg ui.Color
	tone := toneSlate
	if filled {
		bg, tone = ui.RGBA(74, 120, 212, 0.12), toneCobalt
		if b.Hovered() {
			bg = ui.RGBA(74, 120, 212, 0.21)
		}
	} else {
		bg = ui.RGBA(25, 28, 36, 0.045)
		if b.Hovered() {
			bg = ui.RGBA(25, 28, 36, 0.095)
			tone = toneInk
		}
	}
	b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 120 * time.Millisecond}))

	pose := ui.Pose{}
	if b.Pressed() {
		pose = ui.Pose{Scale: 0.91}
	}
	b.AnimatePose(pose, ui.Snappy)

	b.Children(func() {
		AnimatedKubaiIcon(c.Key("ic"), iconName, 12, tone, iconAnimOpt{Trigger: b.Hovered()})
	})
	return b
}

// LinkButton renders a quiet disclosure link that smoothly tints cobalt on hover.
func LinkButton(c *ui.Context, label string, baseColor ui.Color) ui.Element {
	return LinkButtonWithIcon(c, label, "", baseColor, true)
}

// LinkButtonWithIcon renders a quiet disclosure link paired with a crisp Kubai
// Duotone micro-icon that smoothly tints cobalt (or coral for danger) on hover.
func LinkButtonWithIcon(c *ui.Context, label, iconName string, baseColor ui.Color, trailing bool) ui.Element {
	b := ui.ButtonBase(c).
		Padding(2, 4).
		Radius(6).
		Gap(5).
		Cursor(ui.CursorPointer).
		Center()

	fg := baseColor
	icTone := toneMuted
	if baseColor == colDanger {
		icTone = toneDanger
	}
	if b.Hovered() {
		if baseColor == colDanger {
			fg = colDanger
			icTone = toneDanger
		} else {
			fg = colCobalt
			icTone = toneCobalt
		}
	}
	animFg := b.AnimateColor("fg", fg, ui.Animation{Duration: 140 * time.Millisecond})
	b.Children(func() {
		icSz := float32(13.5)
		if iconName == "arrow-up-right" {
			icSz = 13
		}
		if iconName != "" && !trailing {
			AnimatedKubaiIcon(c.Key("ic"), iconName, icSz, icTone, iconAnimOpt{Trigger: b.Hovered()})
		}
		ui.Text(c, label).Font(fontSans).FontSize(12).FontWeight(500).TextColor(animFg).SingleLine()
		if iconName != "" && trailing {
			AnimatedKubaiIcon(c.Key("ic"), iconName, icSz, icTone, iconAnimOpt{Trigger: b.Hovered()})
		}
	})
	return b
}

// FloatingNavPill renders the centered frosted capsule nav with a real
// spring-sliding pure-white active pill and animated 14px Kubai Duotone icons.
func FloatingNavPill(c *ui.Context, activeIdx int, labels []string, icons []string, navPulse int) (clicked int) {
	clicked = -1
	const (
		tabW   float32 = 76
		tabH   float32 = 30
		tabGap float32 = 2
		pad    float32 = 3.5
	)

	nav := ui.Row(c.Key("floating-nav")).
		Padding(pad).
		Gap(tabGap).
		Radius(radiusPill).
		Border(1, colLine).
		Shadow(0, 4, 18, -8, colShadowCard).
		InsetShadow(0, 1, 0, 0, colInnerHL).
		Draw(func(p *ui.Painter, r ui.Rect) {
			drawFrostedSurface(p, r, radiusPill, colGlassNav, 20, 0.004)
		})

	nav.Children(func() {
		// Sliding pure-white active pill behind the tab labels.
		slider := ui.Box(c.Key("nav-pill-slider")).
			Absolute().
			Top(pad).
			Left(pad).
			Size(tabW, tabH).
			Radius(radiusPill).
			Background(colPureWhite).
			Shadow(0, 1, 3, 0, colShadowSm).
			ZIndex(-1).
			PassThrough()
		targetX := float32(activeIdx) * (tabW + tabGap)
		slider.Translate(slider.AnimateTo("x", targetX, ui.Snappy), 0)

		for i, lbl := range labels {
			idx := i
			isActive := idx == activeIdx
			btn := ui.ButtonBase(c.Key(fmt.Sprintf("nav-tab-%d", idx))).
				Size(tabW, tabH).
				Radius(radiusPill).
				Gap(5).
				Cursor(ui.CursorPointer).
				Center()
			if btn.Clicked() {
				clicked = idx
			}
			col := ink2
			icTone := toneMuted
			if isActive {
				col = ink1
				icTone = toneCobalt
			} else if btn.Hovered() {
				col = ink1
				icTone = toneSlate
			}
			animCol := btn.AnimateColor("c", col, ui.Animation{Duration: 150 * time.Millisecond})
			btn.Children(func() {
				if idx < len(icons) && icons[idx] != "" {
					p := 0
					if isActive {
						p = navPulse
					}
					AnimatedKubaiIcon(c.Key("ic"), icons[idx], 14, icTone, iconAnimOpt{
						Trigger: btn.Hovered(),
						Pulse:   p,
					})
				}
				ui.Text(c, lbl).Font(fontSans).FontSize(12.5).FontWeight(500).TextColor(animCol).SingleLine()
			})
		}
	})
	return clicked
}

// SmoothSeg renders a compact sliding-capsule segmented control (used for
// calf feeling `正常 / 酸胀 / 刺痛` and trend metric tabs `步数 / 能量 / 距离 / 爬楼`).
func SmoothSeg(c *ui.Context, key string, selected *int, itemW float32, warnLast bool, labels ...string) bool {
	changed := false
	const (
		itemH float32 = 24
		gap   float32 = 2
		pad   float32 = 3
	)
	ui.Row(c.Key(key)).
		Padding(pad).
		Gap(gap).
		Radius(radiusSeg).
		Background(colWell).
		AlignSelf(ui.Start).
		Children(func() {
			slider := ui.Box(c.Key(key + "-slider")).
				Absolute().
				Top(pad).
				Left(pad).
				Size(itemW, itemH).
				Radius(6.5).
				Background(colPureWhite).
				Shadow(0, 1, 3, 0, colShadowSm).
				ZIndex(-1).
				PassThrough()
			targetX := float32(*selected) * (itemW + gap)
			slider.Translate(slider.AnimateTo("x", targetX, ui.Snappy), 0)

			for i, lbl := range labels {
				idx := i
				active := *selected == idx
				btn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-%d", key, idx))).
					Size(itemW, itemH).
					Radius(6.5).
					Cursor(ui.CursorPointer).
					Center()
				if btn.Clicked() && *selected != idx {
					*selected = idx
					changed = true
				}
				fg := ink2
				if active {
					fg = ink1
					if warnLast && idx == len(labels)-1 {
						fg = colDanger
					}
				} else if btn.Hovered() {
					fg = ink1
				}
				btn.Children(func() {
					ui.Text(c, lbl).Font(fontSans).FontSize(12).FontWeight(500).TextColor(fg).SingleLine()
				})
			}
		})
	return changed
}

// AnimatedProgressTrack draws a silky-smooth gradient progress track with
// optional threshold tick mark (e.g. 1400/1600 calorie floor).
func AnimatedProgressTrack(c *ui.Context, key string, fraction float64, indigo bool, danger bool, tickFrac float64) {
	clamped := float32(fraction)
	if clamped < 0 {
		clamped = 0
	}
	if clamped > 1 {
		clamped = 1
	}

	bar := ui.Box(c.Key(key)).Height(6).FillWidth()
	anim := bar.AnimateTo("w", clamped, ui.Animation{
		Duration: 250 * time.Millisecond,
		Ease:     ui.CubicBezier(0.22, 1, 0.36, 1),
	})

	gradFrom, gradTo := colCobaltGradA, colCobaltGradB
	if indigo {
		gradFrom, gradTo = colIndigoGradA, colIndigoGradB
	}
	if danger {
		gradFrom, gradTo = colDanger, ui.Hex("#E3726B")
	}

	bar.Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, colTrack, 3)
		if anim > 0.002 {
			w := max(r.W*anim, 6)
			if w > r.W {
				w = r.W
			}
			p.FillGradient(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, ui.LinearGradient{
				From:  gradFrom,
				To:    gradTo,
				Angle: 90,
			}, 3)
		}
		if tickFrac > 0 && tickFrac < 1 {
			tx := r.X + r.W*float32(tickFrac)
			p.Fill(ui.Rect{X: tx - 0.75, Y: r.Y - 3, W: 1.5, H: r.H + 6}, ui.RGBA(25, 28, 36, 0.28), 0.75)
		}
	})
}

// RoutineCheckRow renders a refined glacier-cobalt checkbox row matching `.chk`.
func RoutineCheckRow(c *ui.Context, key string, checked *bool, label string, meta string) bool {
	changed := false
	row := ui.ButtonBase(c.Key(key)).
		Padding(3, 0).
		Justify(ui.SpaceBetween).
		AlignItems(ui.Center).
		Cursor(ui.CursorPointer)
	if row.Clicked() {
		*checked = !*checked
		changed = true
	}

	isOn := *checked
	checkProg := row.AnimateTo("chk", boolToFloat(isOn), ui.Snappy)
	pose := ui.Pose{}
	if row.Pressed() {
		pose = ui.Pose{Scale: 0.99}
	}
	row.AnimatePose(pose, ui.Snappy)

	row.Children(func() {
		ui.Row(c).Gap(11).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(18, 18).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
				bg := ui.RGBA(255, 255, 255, 0.85).Mix(colCobalt, checkProg)
				bdr := colLineStrong.Mix(colCobalt, checkProg)
				p.Fill(r, bg, 6)
				p.Stroke(r, bdr, 6, 1.25)
				if checkProg > 0.05 {
					chk := (&ui.Path{}).
						MoveTo(r.X+4.8, r.Y+9.3).
						LineTo(r.X+7.8, r.Y+12.3).
						LineTo(r.X+13.4, r.Y+6.0)
					p.StrokePath(chk.Trim(0, checkProg), 1.85, colPureWhite)
				}
			})
			txt := ui.Text(c, label).Font(fontSans).FontSize(13.5).FontWeight(400).SingleLine()
			if isOn {
				txt.TextColor(ink3).Strikethrough()
			} else {
				txt.TextColor(ink1)
			}
		})
		if meta != "" {
			ui.Text(c, meta).Font(fontSans).FontSize(11.5).FontFeatures("tnum").TextColor(ink3).SingleLine()
		}
	})
	return changed
}

func boolToFloat(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

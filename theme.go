package main

import "github.com/egoist/mygo/ui"

func halcyonTheme() *ui.Theme {
	t := ui.LightTheme()
	t.Background = colPage
	t.Surface = ui.RGBA(255, 255, 255, 0.85)
	t.SurfaceHover = colPureWhite
	t.SurfacePressed = colWellHover
	t.Border = colLineStrong
	t.Text = ink1
	t.TextMuted = ink3
	t.Accent = colCobalt
	t.AccentHover = colAccentHover
	t.AccentPressed = colAccentDeep
	t.AccentText = ui.Hex("#FBFBFD")
	t.InactiveAccent = colCobalt
	t.Danger = colDanger
	t.Warning = colAmber
	t.Success = colCobalt
	t.Selection = colCobaltTint
	t.Focus = colCobalt.Alpha(0.45)
	t.Inverse = ink1
	t.InverseText = colPage
	t.Scrollbar = ui.RGBA(55, 59, 68, 0.20)
	t.ScrollbarWidth = 5
	t.Radius = radiusBtn
	t.Spacing = 4
	t.FontSize = 13
	t.Font = fontSans
	return t
}

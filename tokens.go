package main

import "github.com/egoist/mygo/ui"

// Halcyon v3 Minimal — Glazed Porcelain & Misty Cobalt on Archival Cotton Paper.
// Zero green. Zero harsh pure black. Zero flat sterile white.

var (
	// Architectural Paper Surfaces
	colFolio       = ui.Hex("#DFDCD4") // Left folio oat-linen spine
	colPage        = ui.Hex("#F2EFE9") // Right editorial ivory cotton paper
	colGlass       = ui.RGBA(252, 250, 246, 0.74)
	colGlassNav    = ui.RGBA(252, 250, 246, 0.66)
	colGlassStrong = ui.RGBA(254, 253, 250, 0.94)
	colPureWhite   = ui.Hex("#FFFFFF")
	colWell        = ui.RGBA(25, 28, 36, 0.038)
	colWellHover   = ui.RGBA(25, 28, 36, 0.068)
	colTrack       = ui.RGBA(25, 28, 36, 0.068)

	// Hairlines & Soft Shadows
	colLine        = ui.RGBA(25, 28, 36, 0.075)
	colLineFaint   = ui.RGBA(25, 28, 36, 0.048)
	colLineStrong  = ui.RGBA(25, 28, 36, 0.14)
	colFolioBorder = ui.RGBA(25, 28, 36, 0.085)
	colInnerHL     = ui.RGBA(255, 255, 255, 0.88)
	colShadowSm    = ui.RGBA(20, 24, 34, 0.065)
	colShadowCard  = ui.RGBA(20, 24, 34, 0.065)
	colShadowPop   = ui.RGBA(18, 22, 34, 0.16)

	// Soft Slate-Charcoal Ink Scale (NEVER pure black)
	ink1 = ui.Hex("#373B44")
	ink2 = ui.Hex("#666B76")
	ink3 = ui.Hex("#9297A2")
	ink4 = ui.Hex("#B8BCC5")

	// Misty Cobalt & Glazed Porcelain Accent Family
	colCobalt       = ui.Hex("#4A78D4")
	colAccentTop    = ui.Hex("#5482DE")
	colAccentBot    = ui.Hex("#4673CE")
	colAccentHover  = ui.Hex("#416EC9")
	colAccentDeep   = ui.Hex("#3B64B8")
	colAccentShadow = ui.RGBA(74, 120, 212, 0.30)
	colCobaltSoft   = ui.RGBA(74, 120, 212, 0.10)
	colCobaltTint   = ui.RGBA(74, 120, 212, 0.13)
	colCobaltHover  = ui.RGBA(74, 120, 212, 0.19)
	colCobaltBorder = ui.RGBA(74, 120, 212, 0.22)
	colCobaltLine   = ui.RGBA(59, 110, 214, 0.42)

	// Smooth Progress & Chart Gradients
	colCobaltGradA = ui.Hex("#5685DF")
	colCobaltGradB = ui.Hex("#89B2F7")
	colIndigoGradA = ui.Hex("#6E7EE3")
	colIndigoGradB = ui.Hex("#A3AEF7")

	// Secondary Milestone & Stop-Loss Semantics (Strictly Gated)
	colAmber      = ui.Hex("#C08644")
	colAmberLine  = ui.RGBA(196, 131, 59, 0.52)
	colDanger     = ui.Hex("#CF4C43")
	colDangerBg   = ui.RGBA(253, 241, 240, 0.92)
	colDangerSoft = ui.RGBA(207, 76, 67, 0.085)
	colDangerLine = ui.RGBA(207, 76, 67, 0.24)
)

const (
	fontSans  = "-apple-system, PingFang SC, Hiragino Sans GB, Helvetica Neue"
	fontSerif = "New York, Iowan Old Style, Georgia, Songti SC"
	fontMono  = "SF Mono, Menlo, PingFang SC"
)

const (
	folioWidth  float32 = 392
	drawerWidth float32 = 340
)

const (
	radiusCard   float32 = 16
	radiusPreset float32 = 13
	radiusBtn    float32 = 9
	radiusSeg    float32 = 9
	radiusPill   float32 = 999
)

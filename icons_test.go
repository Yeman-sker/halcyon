package main

import (
	"image/color"
	"strings"
	"testing"
)

func TestAllKubaiDuotoneIconsCompileAndRasterize(t *testing.T) {
	names := allKubaiIconNames()
	if len(names) != 28 {
		t.Fatalf("expected 28 embedded Kubai Duotone icons, got %d (%v)", len(names), names)
	}

	tones := []iconTone{toneSlate, toneInk, toneMuted, toneCobalt, toneDanger, toneOnGlaze}
	for _, name := range names {
		for _, tone := range tones {
			raw, err := buildKubaiSVG(name, tone)
			if err != nil {
				t.Fatalf("buildKubaiSVG(%q, %d): %v", name, tone, err)
			}
			src := string(raw)
			if strings.Contains(src, "var(--kd-b") || strings.Contains(src, "color-mix(") {
				t.Fatalf("icon %q tone %d still contains unrewritten CSS var/color-mix", name, tone)
			}
			if strings.Contains(src, "currentColor") {
				t.Fatalf("icon %q tone %d still contains unrewritten currentColor", name, tone)
			}

			svg := kubaiSVG(name, tone)
			img := svg.Image(32, 32, color.NRGBA{R: 0x37, G: 0x3B, B: 0x44, A: 0xFF})
			if img == nil {
				t.Fatalf("icon %q tone %d rasterized nil image", name, tone)
			}

			nonEmpty := 0
			hasPureBlack := 0
			for y := 0; y < 32; y++ {
				for x := 0; x < 32; x++ {
					px := img.RGBAAt(x, y)
					if px.A > 10 {
						nonEmpty++
						if px.R < 5 && px.G < 5 && px.B < 5 && px.A > 200 {
							hasPureBlack++
						}
					}
				}
			}
			if nonEmpty < 25 {
				t.Fatalf("icon %q tone %d rasterized too few visible pixels (%d)", name, tone, nonEmpty)
			}
			if hasPureBlack > 0 {
				t.Fatalf("icon %q tone %d leaked %d pure-black pixels (broken duotone rewrite or mask)", name, tone, hasPureBlack)
			}
		}
	}
}

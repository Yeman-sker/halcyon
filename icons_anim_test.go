package main

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAnimatedKubaiLayerSplitColorComplianceAndKeyframes(t *testing.T) {
	names := allKubaiIconNames()
	if len(names) != 28 {
		t.Fatalf("expected 28 icons, got %d", len(names))
	}

	tones := []iconTone{toneSlate, toneInk, toneMuted, toneCobalt, toneDanger, toneOnGlaze}

	for _, name := range names {
		for _, tone := range tones {
			entry := kubaiLayers(name, tone)
			if len(entry.layers) == 0 {
				t.Fatalf("icon %q tone %d split into 0 layers", name, tone)
			}

			// Verify every split layer rasterizes cleanly with zero pure-black or green leaks.
			for _, layer := range entry.layers {
				img := layer.svg.Image(32, 32, color.NRGBA{R: 0x37, G: 0x3B, B: 0x44, A: 0xFF})
				if img == nil {
					t.Fatalf("icon %q[%s] tone %d rasterized nil", name, layer.id, tone)
				}
				nonEmpty := 0
				pureBlack := 0
				vividGreen := 0
				for y := 0; y < 32; y++ {
					for x := 0; x < 32; x++ {
						px := img.RGBAAt(x, y)
						if px.A > 10 {
							nonEmpty++
							if px.R < 5 && px.G < 5 && px.B < 5 && px.A > 200 {
								pureBlack++
							}
							if int(px.G)-int(px.R) > 35 && int(px.G)-int(px.B) > 35 && px.A > 60 {
								vividGreen++
							}
						}
					}
				}
				if nonEmpty < 4 {
					t.Fatalf("icon %q[%s] tone %d rasterized empty (%d pixels)", name, layer.id, tone, nonEmpty)
				}
				if pureBlack > 0 {
					t.Fatalf("icon %q[%s] tone %d leaked %d pure-black pixels", name, layer.id, tone, pureBlack)
				}
				if vividGreen > 0 {
					t.Fatalf("icon %q[%s] tone %d leaked %d green pixels", name, layer.id, tone, vividGreen)
				}
			}
		}

		// Verify strict identity at t=0 and t=1, and real non-trivial motion at mid-keyframes.
		entry := kubaiLayers(name, toneCobalt)
		idPose := identityPose(entry.vbSize)
		hasMotion := false

		for _, layer := range entry.layers {
			p0 := evalIconAnim(name, layer.id, entry.vbSize, 0)
			p1 := evalIconAnim(name, layer.id, entry.vbSize, 1)
			for tag, p := range map[string]layerPose{"t=0": p0, "t=1": p1} {
				if math.Abs(float64(p.tx)) > 1e-4 || math.Abs(float64(p.ty)) > 1e-4 ||
					math.Abs(float64(p.sx-1)) > 1e-4 || math.Abs(float64(p.sy-1)) > 1e-4 ||
					math.Abs(float64(p.rotDeg)) > 1e-4 || math.Abs(float64(p.opacity-1)) > 1e-4 {
					t.Fatalf("icon %q[%s] not strictly at rest at %s: %+v (want %+v)", name, layer.id, tag, p, idPose)
				}
			}
			for _, probe := range []float32{0.22, 0.38, 0.55, 0.72} {
				pm := evalIconAnim(name, layer.id, entry.vbSize, probe)
				if math.Abs(float64(pm.tx)) > 0.05 || math.Abs(float64(pm.ty)) > 0.05 ||
					math.Abs(float64(pm.sx-1)) > 0.02 || math.Abs(float64(pm.sy-1)) > 0.02 ||
					math.Abs(float64(pm.rotDeg)) > 1.0 || math.Abs(float64(pm.opacity-1)) > 0.05 {
					hasMotion = true
				}
			}
		}
		if !hasMotion {
			t.Fatalf("icon %q produced no visible motion across mid-keyframes", name)
		}
	}
}

func TestAnimatedKubaiEventTriggerSettlesCleanly(t *testing.T) {
	pulse := 0
	view := func(c *ui.Context) {
		c.Root().Background(colPage).Center().Children(func() {
			AnimatedKubaiIcon(c.Key("test-sun"), "sun", 24, toneCobalt, iconAnimOpt{Pulse: pulse})
		})
	}

	tt := ui.NewTester(view, 120, 120)
	if tt.FramePending() {
		t.Fatalf("expected idle icon at rest to request zero animation frames")
	}

	// Trigger one-shot animation cycle and verify it settles back to idle.
	pulse++
	tt.Frame()
	if !tt.FramePending() {
		t.Fatalf("expected animated icon to drive frames after pulse trigger")
	}
	tt.Advance(240 * time.Millisecond)
	tt.Advance(500 * time.Millisecond)
	if tt.FramePending() {
		t.Fatalf("expected animated icon to settle back to idle after duration")
	}
}

package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestRenderSharePosterDimensionsAndVariants(t *testing.T) {
	base := posterData{
		DateDot:       "2026.12.08",
		DateISO:       "2026-12-08",
		DayIndex:      1,
		DurationDays:  60,
		ActiveCal:     582,
		Steps:         11818,
		DistanceKm:    8.25,
		Flights:       63,
		HasHealth:     true,
		CardioDone:    true,
		StretchDone:   true,
		StrengthDone:  true,
		WaterMl:       1750,
		HideWeight:    true,
		CurrentWeight: 84.0,
		TargetMinKg:   74.0,
		Phase:         1,
		RemainingDays: 59,
		ProgressRatio: 1.0 / 60.0,
	}

	imgPriv, pngPriv, err := renderPosterPNG(base)
	if err != nil {
		t.Fatalf("renderPosterPNG (privacy): %v", err)
	}
	if imgPriv.Bounds().Dx() != 1200 || imgPriv.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected poster dimensions: %v, want 1200x1600", imgPriv.Bounds())
	}
	if _, err := png.Decode(bytes.NewReader(pngPriv)); err != nil {
		t.Fatalf("encoded PNG failed decode: %v", err)
	}

	withWeight := base
	withWeight.HideWeight = false
	imgFull, pngFull, err := renderPosterPNG(withWeight)
	if err != nil {
		t.Fatalf("renderPosterPNG (with weight): %v", err)
	}
	if imgFull.Bounds().Dx() != 1200 || imgFull.Bounds().Dy() != 1600 {
		t.Fatalf("unexpected full poster dimensions: %v", imgFull.Bounds())
	}
	if bytes.Equal(pngPriv, pngFull) {
		t.Fatalf("expected privacy toggle to produce visually distinct poster PNGs")
	}
}

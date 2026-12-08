package main

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

var (
	//go:embed shaders/folio_bg.kage
	folioBGSource string
	//go:embed shaders/page_bg.kage
	pageBGSource string
	//go:embed shaders/folio_art.kage
	folioArtSource string
	//go:embed shaders/frosted_vellum.kage
	frostedVellumSource string

	//go:embed design/assets/norm-folio-1-today.jpg
	artTodayJPG []byte
	//go:embed design/assets/norm-folio-2-trends.jpg
	artTrendsJPG []byte
	//go:embed design/assets/norm-folio-3-log.jpg
	artLogJPG []byte
	//go:embed design/assets/norm-folio-4-sprint.jpg
	artSprintJPG []byte
)

var (
	folioBGShader       = shader.MustCompile(folioBGSource)
	pageBGShader        = shader.MustCompile(pageBGSource)
	folioArtShader      = shader.MustCompile(folioArtSource)
	frostedVellumShader = shader.MustCompile(frostedVellumSource)
)

var (
	artOpacityVar  = folioArtShader.Uniform("Opacity")
	vellumTintVar  = frostedVellumShader.Uniform("Tint")
	vellumGrainVar = frostedVellumShader.Uniform("Grain")
)

var (
	folioArtOnce sync.Once
	folioArtMap  map[pageID]*ui.Bitmap
)

func folioBitmap(p pageID) *ui.Bitmap {
	folioArtOnce.Do(func() {
		folioArtMap = make(map[pageID]*ui.Bitmap, 4)
		for id, raw := range map[pageID][]byte{
			pageToday:  artTodayJPG,
			pageTrends: artTrendsJPG,
			pageLog:    artLogJPG,
			pageSprint: artSprintJPG,
		} {
			if bm, err := ui.DecodeBitmap(raw); err == nil {
				folioArtMap[id] = bm
			}
		}
	})
	return folioArtMap[p]
}

func drawFolioBackground(p *ui.Painter, r ui.Rect) {
	if !p.Accelerated() {
		p.Fill(r, colFolio, 0)
		return
	}
	folioBGShader.Draw(p, r, shader.Options{})
}

func drawPageBackground(p *ui.Painter, r ui.Rect) {
	if !p.Accelerated() {
		p.Fill(r, colPage, 0)
		return
	}
	pageBGShader.Draw(p, r, shader.Options{})
}

func drawFolioArtifact(p *ui.Painter, r ui.Rect, bm *ui.Bitmap, opacity float32) {
	if bm == nil || opacity <= 0.005 {
		return
	}
	if !p.Accelerated() {
		p.Image(bm, r, ui.Cover)
		return
	}
	vals := folioArtShader.NewValues().Float(artOpacityVar, opacity)
	folioArtShader.Draw(p, r, shader.Options{
		Values: vals,
		Images: [4]*ui.Bitmap{bm},
	})
}

func drawFrostedSurface(p *ui.Painter, r ui.Rect, radius float32, tint ui.Color, blur float32, grain float32) {
	if !p.Accelerated() {
		p.Fill(r, tint, radius)
		return
	}
	vals := frostedVellumShader.NewValues().Color(vellumTintVar, tint).Float(vellumGrainVar, grain)
	frostedVellumShader.Draw(p, r, shader.Options{
		Values:       vals,
		Radius:       radius,
		BackdropBlur: blur,
	})
}

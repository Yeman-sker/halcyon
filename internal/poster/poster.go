package poster

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

const (
	LogicalW = 600
	LogicalH = 800
	Scale    = 2.0 // 1200 × 1600 3:4 collector print
)

//go:embed assets/norm-folio-1-today.jpg
var artTodayJPG []byte

//go:embed assets/icons/*.svg
var posterIconsFS embed.FS

// Data captures the immutable snapshot rendered onto the 1200×1600 Halcyon
// collector share poster.
type Data struct {
	DateDot       string  // e.g. "2026.12.08"
	DateISO       string  // e.g. "2026-12-08"
	DayIndex      int     // e.g. 1
	DurationDays  int     // e.g. 60
	ActiveCal     float64 // e.g. 582
	Steps         int     // e.g. 11818
	DistanceKm    float64 // e.g. 8.25
	Flights       int     // e.g. 63
	HasHealth     bool
	CardioDone    bool
	StretchDone   bool
	StrengthDone  bool
	WaterMl       int
	HideWeight    bool
	CurrentWeight float64
	TargetMinKg   float64
	Phase         int
	RemainingDays int
	ProgressRatio float64
}

func (d Data) CacheKey() string {
	return fmt.Sprintf("%s|%d|%d|%.0f|%d|%.2f|%d|%v|%v|%v|%v|%d|%v|%.1f|%.0f|%d|%d",
		d.DateISO, d.DayIndex, d.DurationDays, d.ActiveCal, d.Steps, d.DistanceKm, d.Flights,
		d.HasHealth, d.CardioDone, d.StretchDone, d.StrengthDone, d.WaterMl,
		d.HideWeight, d.CurrentWeight, d.TargetMinKg, d.Phase, d.RemainingDays)
}

var (
	fontSans  = "-apple-system, BlinkMacSystemFont, PingFang SC, Hiragino Sans GB, Helvetica Neue, sans-serif"
	fontSerif = "New York, Iowan Old Style, Georgia, Songti SC, STSong, serif"

	ink1          = ui.Hex("#373B44")
	ink3          = ui.Hex("#9297A2")
	colCobalt     = ui.Hex("#4A78D4")
	colAccentDeep = ui.Hex("#3B64B8")
)

const (
	kubaiFillToken   = `fill="#000" style="fill:var(--kd-b,color-mix(in srgb,currentColor 40%,#fff))"`
	kubaiStrokeToken = `stroke="#000" style="stroke:var(--kd-b,color-mix(in srgb,currentColor 40%,#fff))"`
)

var (
	assetsOnce    sync.Once
	paperBM       *ui.Bitmap
	featherBM     *ui.Bitmap
	iconCacheMu   sync.RWMutex
	iconCache     = make(map[string]*ui.SVG)
)

func ensureAssets() {
	assetsOnce.Do(func() {
		paperBM = ui.NewBitmap(buildPaperRGBA(LogicalW*2, LogicalH*2))
		featherBM = ui.NewBitmap(buildFeatheredArtifactRGBA(artTodayJPG))
	})
}

func posterIconSVG(name string, cobalt bool) *ui.SVG {
	key := name
	if cobalt {
		key += ":cobalt"
	} else {
		key += ":slate"
	}
	iconCacheMu.RLock()
	if cached, ok := iconCache[key]; ok {
		iconCacheMu.RUnlock()
		return cached
	}
	iconCacheMu.RUnlock()

	raw, err := posterIconsFS.ReadFile("assets/icons/" + name + ".svg")
	if err != nil {
		panic(fmt.Sprintf("poster icon %q: %v", name, err))
	}
	primary, secFill, secOp, secStroke := "#585D68", "#4A78D4", "0.20", "#8BAEE8"
	if cobalt {
		primary, secFill, secOp, secStroke = "#4A78D4", "#4A78D4", "0.24", "#86ACEA"
	}
	s := string(raw)
	s = strings.ReplaceAll(s, kubaiFillToken, fmt.Sprintf(`fill="%s" fill-opacity="%s"`, secFill, secOp))
	s = strings.ReplaceAll(s, kubaiStrokeToken, fmt.Sprintf(`stroke="%s"`, secStroke))
	s = strings.ReplaceAll(s, `var(--ki-b, currentColor)`, primary)
	s = strings.ReplaceAll(s, `currentColor`, primary)

	parsed, err := ui.ParseSVG([]byte(s))
	if err != nil {
		panic(fmt.Sprintf("parse poster icon %q: %v", name, err))
	}
	iconCacheMu.Lock()
	iconCache[key] = parsed
	iconCacheMu.Unlock()
	return parsed
}

func buildPaperRGBA(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	pix := img.Pix
	fw, fh := float64(w), float64(h)

	for y := 0; y < h; y++ {
		v := float64(y) / fh
		rowOff := y * img.Stride
		for x := 0; x < w; x++ {
			u := float64(x) / fw

			t := 0.52*v + 0.24*u
			var r, g, b float64
			if t < 0.55 {
				k := t / 0.55
				r = 234.0*(1-k) + 244.0*k
				g = 230.0*(1-k) + 241.0*k
				b = 222.0*(1-k) + 235.0*k
			} else {
				k := (t - 0.55) / 0.45
				r = 244.0*(1-k) + 230.0*k
				g = 241.0*(1-k) + 226.0*k
				b = 235.0*(1-k) + 217.0*k
			}

			dx1, dy1 := (u-0.84)*1.15, (v-0.13)*1.35
			d1 := math.Exp(-(dx1*dx1 + dy1*dy1) * 4.4)
			a1 := 0.17 * d1
			r = r*(1-a1) + 114.0*a1
			g = g*(1-a1) + 160.0*a1
			b = b*(1-a1) + 238.0*a1

			dx2, dy2 := (u-0.50)*1.35, (v-0.31)*1.75
			d2 := math.Exp(-(dx2*dx2 + dy2*dy2) * 3.8)
			a2 := 0.24 * d2
			r = r*(1-a2) + 250.0*a2
			g = g*(1-a2) + 248.0*a2
			b = b*(1-a2) + 244.0*a2

			dx3, dy3 := (u-0.16)*1.2, (v-0.88)*1.4
			d3 := math.Exp(-(dx3*dx3 + dy3*dy3) * 4.8)
			a3 := 0.085 * d3
			r = r*(1-a3) + 218.0*a3
			g = g*(1-a3) + 182.0*a3
			b = b*(1-a3) + 138.0*a3

			hVal := uint32(x*374761393+y*668265263) ^ uint32((x^y)*2246822519)
			hVal = (hVal ^ (hVal >> 13)) * 1274126177
			n := (float64(hVal&0xFF)/255.0 - 0.5) * 4.2
			r = clampByte(r + n)
			g = clampByte(g + n*0.98)
			b = clampByte(b + n*0.92)

			off := rowOff + x*4
			pix[off+0] = uint8(r)
			pix[off+1] = uint8(g)
			pix[off+2] = uint8(b)
			pix[off+3] = 255
		}
	}
	return img
}

func clampByte(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func buildFeatheredArtifactRGBA(jpgData []byte) *image.RGBA {
	src, _, err := image.Decode(bytes.NewReader(jpgData))
	if err != nil {
		return image.NewRGBA(image.Rect(0, 0, 2, 2))
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		ny := (float64(y)+0.5)/float64(h)*2.0 - 1.0
		rowOff := y * out.Stride
		for x := 0; x < w; x++ {
			nx := (float64(x)+0.5)/float64(w)*2.0 - 1.0
			dist := math.Hypot(nx*1.06, ny*1.06)
			alpha := 1.0
			const inner = 0.56
			const outer = 0.96
			if dist >= outer {
				alpha = 0
			} else if dist > inner {
				t := (dist - inner) / (outer - inner)
				s := t * t * (3.0 - 2.0*t)
				alpha = 1.0 - s
			}

			r16, g16, b16, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			a := uint8(math.Round(alpha * 255.0))
			off := rowOff + x*4
			out.Pix[off+0] = uint8(math.Round(float64(r16>>8) * alpha))
			out.Pix[off+1] = uint8(math.Round(float64(g16>>8) * alpha))
			out.Pix[off+2] = uint8(math.Round(float64(b16>>8) * alpha))
			out.Pix[off+3] = a
		}
	}
	return out
}

func renderView(c *ui.Context, d Data) {
	ensureAssets()
	th := ui.LightTheme()
	th.Font = fontSans
	c.SetTheme(th)

	calStr, stepsStr, distStr, flightStr := "—", "—", "—", "—"
	if d.HasHealth {
		calStr = fmt.Sprintf("%.0f", d.ActiveCal)
		stepsStr = formatIntComma(d.Steps)
		distStr = fmt.Sprintf("%.2f", d.DistanceKm)
		flightStr = fmt.Sprintf("%d", d.Flights)
	}

	ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
		p.Image(paperBM, r, ui.Cover)
	}).Padding(24).Children(func() {
		ui.Column(c).
			Fill().
			Radius(20).
			Border(1, ui.RGBA(55, 59, 68, 0.11)).
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.58)).
			Padding(28, 34, 24, 34).
			Justify(ui.SpaceBetween).
			Children(func() {
				ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
					ui.Text(c, "Halcyon").
						Font(fontSerif).FontSize(28).FontWeight(500).LetterSpacing(-0.5).
						TextColor(ink1).SingleLine()
					ui.Textf(c, "%s  ·  DAY %02d / %d", d.DateDot, d.DayIndex, d.DurationDays).
						Font(fontSans).FontSize(11).FontWeight(500).FontFeatures("tnum").
						LetterSpacing(0.8).TextColor(ink3).SingleLine()
				})

				artSz := float32(292)
				if !d.HideWeight {
					artSz = 256
				}
				ui.Box(c).FillWidth().Height(artSz + 10).Center().Children(func() {
					ui.Image(c, featherBM).Size(artSz, artSz)
				})

				ui.Column(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "ACTIVE ENERGY · 今日消耗").
						Font(fontSans).FontSize(10.5).FontWeight(500).
						LetterSpacing(1.5).TextColor(ink3).SingleLine()

					ui.Row(c).AlignItems(ui.Baseline).Gap(8).Margin(4, 0, 0, 0).Children(func() {
						ui.Text(c, calStr).
							Font(fontSans).FontSize(64).FontWeight(500).FontFeatures("tnum").
							LetterSpacing(-2.0).TextColor(colCobalt).SingleLine()
						ui.Text(c, "kcal").
							Font(fontSans).FontSize(19).FontWeight(400).
							TextColor(ink3).SingleLine()
					})

					ui.Box(c).Height(1).FillWidth().Background(ui.RGBA(55, 59, 68, 0.09)).Margin(18, 8, 20, 8)

					ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Padding(0, 12).Children(func() {
						statCol(c, "hiking-boot", "步数", stepsStr, "步")
						ui.Box(c).Width(1).Height(34).Background(ui.RGBA(55, 59, 68, 0.09))
						statCol(c, "route", "距离", distStr, "km")
						ui.Box(c).Width(1).Height(34).Background(ui.RGBA(55, 59, 68, 0.09))
						statCol(c, "ladder", "爬楼", flightStr, "层")
					})

					type stamp struct {
						icon string
						text string
					}
					var stamps []stamp
					if d.CardioDone {
						stamps = append(stamps, stamp{icon: "circle-check", text: "有氧课表"})
					}
					if d.StretchDone {
						stamps = append(stamps, stamp{icon: "circle-check", text: "小腿拉伸"})
					}
					if d.StrengthDone {
						stamps = append(stamps, stamp{icon: "circle-check", text: "睡前保肌"})
					}
					if d.WaterMl >= 1500 && len(stamps) < 3 {
						stamps = append(stamps, stamp{icon: "droplet", text: fmt.Sprintf("饮水 %s ml", formatIntComma(d.WaterMl))})
					}
					if len(stamps) == 0 {
						stamps = append(stamps, stamp{icon: "sun", text: "轻盈节律 · 今日记录"})
					}

					ui.Row(c).Gap(8).Margin(20, 0, 0, 0).AlignItems(ui.Center).Children(func() {
						for _, st := range stamps {
							ui.Row(c).
								Padding(5, 12).
								Radius(999).
								Gap(5).
								AlignItems(ui.Center).
								Background(ui.RGBA(74, 120, 212, 0.10)).
								Border(1, ui.RGBA(74, 120, 212, 0.22)).
								Children(func() {
									ui.Image(c, posterIconSVG(st.icon, true)).Size(13, 13).Shrink(0)
									ui.Text(c, st.text).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(colAccentDeep).SingleLine()
								})
						}
					})

					if !d.HideWeight {
						phaseLbl := "第一阶段"
						if d.Phase >= 2 {
							phaseLbl = "第二阶段"
						}
						nowIdx := int(math.Round(d.ProgressRatio * 25))
						if d.DayIndex <= 1 {
							nowIdx = 0
						}
						if nowIdx > 25 {
							nowIdx = 25
						}

						ui.Column(c).
							FillWidth().
							Margin(16, 4, 0, 4).
							Padding(10, 16).
							Radius(12).
							Background(ui.RGBA(255, 255, 255, 0.46)).
							Border(1, ui.RGBA(55, 59, 68, 0.08)).
							Children(func() {
								ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
									ui.RichText(c,
										ui.Span{Text: fmt.Sprintf("%.1f", d.CurrentWeight), Font: fontSans, Size: 14, Weight: 600, Color: ink1, Features: "tnum"},
										ui.Span{Text: fmt.Sprintf(" → %.0f kg", d.TargetMinKg), Font: fontSans, Size: 11.5, Weight: 400, Color: ink3, Features: "tnum"},
									)
									ui.Textf(c, "%s · 剩 %d 天", phaseLbl, d.RemainingDays).
										Font(fontSans).FontSize(11).FontFeatures("tnum").TextColor(ink3).SingleLine()
								})
								ui.Box(c).Height(12).FillWidth().Margin(8, 0, 0, 0).Draw(func(p *ui.Painter, r ui.Rect) {
									const ticks = 26
									for i := 0; i < ticks; i++ {
										x := r.X + (r.W-2.5)*float32(i)/float32(ticks-1)
										switch {
										case i == nowIdx:
											p.Fill(ui.Rect{X: x, Y: r.Y, W: 2.5, H: 12}, colCobalt, 1)
										case i%5 == 0:
											p.Fill(ui.Rect{X: x, Y: r.Y + 3, W: 1, H: 9}, ui.RGBA(25, 28, 36, 0.30), 0.5)
										default:
											p.Fill(ui.Rect{X: x, Y: r.Y + 7, W: 1, H: 5}, ui.RGBA(25, 28, 36, 0.15), 0.5)
										}
									}
								})
							})
					}
				})

				ui.Column(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
					ui.Box(c).Height(1).FillWidth().Background(ui.RGBA(55, 59, 68, 0.07))
					ui.Text(c, "Halcyon  ·  轻盈的每一日").
						Font(fontSans).FontSize(10.5).FontWeight(400).
						LetterSpacing(1.8).TextColor(ink3).SingleLine()
				})
			})
	})
}

func statCol(c *ui.Context, iconName, label, val, unit string) {
	ui.Column(c).AlignItems(ui.Center).Gap(5).MinWidth(120).Children(func() {
		ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
			ui.Image(c, posterIconSVG(iconName, false)).Size(13, 13).Shrink(0)
			ui.Text(c, label).Font(fontSans).FontSize(11).FontWeight(500).TextColor(ink3).SingleLine()
		})
		ui.RichText(c,
			ui.Span{Text: val, Font: fontSans, Size: 23, Weight: 500, Color: ink1, Features: "tnum", LetterSpacing: -0.6},
			ui.Span{Text: " " + unit, Font: fontSans, Size: 11.5, Weight: 400, Color: ink3},
		)
	})
}

// RenderPNG renders the 1200×1600 collector share card headlessly via MyGo's
// pure-Go software renderer and encodes lossless PNG bytes.
func RenderPNG(d Data) (*image.RGBA, []byte, error) {
	img := ui.Render(func(c *ui.Context) {
		renderView(c, d)
	}, LogicalW, LogicalH, Scale)
	if img == nil {
		return nil, nil, fmt.Errorf("render poster returned nil image")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, nil, fmt.Errorf("encode poster png: %w", err)
	}
	return img, buf.Bytes(), nil
}

// WriteFileAtomic saves bytes to dst via a same-directory temp file + rename.
func WriteFileAtomic(dst string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".halcyon-poster-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, perm); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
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

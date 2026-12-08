package main

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/icons/*.svg
var kubaiIconsFS embed.FS

// iconTone selects a Halcyon v3 semantic Duotone palette for Kubai Icons.
// Every tone adheres strictly to the zero-green, zero-pure-black visual system.
type iconTone int

const (
	toneSlate   iconTone = iota // Soft slate ink (#585D68) + translucent glacier blue fill
	toneInk                     // Headline slate ink (#373B44) + translucent glacier blue fill
	toneMuted                   // Quiet slate ink (#868B96) + whisper glacier blue fill
	toneCobalt                  // Glacier cobalt (#4A78D4) + translucent glacier blue fill
	toneDanger                  // Coral red-line (#CF4C43) + translucent coral fill
	toneOnGlaze                 // Porcelain white (#FBFBFD) + translucent white fill on glaze buttons
)

type toneSpec struct {
	primary   string // replaces currentColor
	secFill   string // replaces Kubai --kd-b fill
	secOp     string // fill-opacity for Kubai --kd-b fill
	secStroke string // replaces Kubai --kd-b stroke (opaque pastel so strokes stay crisp)
}

var kubaiToneSpecs = map[iconTone]toneSpec{
	toneSlate: {
		primary:   "#585D68",
		secFill:   "#4A78D4",
		secOp:     "0.20",
		secStroke: "#8BAEE8",
	},
	toneInk: {
		primary:   "#373B44",
		secFill:   "#4A78D4",
		secOp:     "0.22",
		secStroke: "#7EA5E6",
	},
	toneMuted: {
		primary:   "#868B96",
		secFill:   "#4A78D4",
		secOp:     "0.16",
		secStroke: "#9FBCE8",
	},
	toneCobalt: {
		primary:   "#4A78D4",
		secFill:   "#4A78D4",
		secOp:     "0.24",
		secStroke: "#86ACEA",
	},
	toneDanger: {
		primary:   "#CF4C43",
		secFill:   "#CF4C43",
		secOp:     "0.20",
		secStroke: "#E6948E",
	},
	toneOnGlaze: {
		primary:   "#FBFBFD",
		secFill:   "#FFFFFF",
		secOp:     "0.30",
		secStroke: "#CFE0FB",
	},
}

const (
	kubaiFillToken   = `fill="#000" style="fill:var(--kd-b,color-mix(in srgb,currentColor 40%,#fff))"`
	kubaiStrokeToken = `stroke="#000" style="stroke:var(--kd-b,color-mix(in srgb,currentColor 40%,#fff))"`
)

type svgCacheKey struct {
	name string
	tone iconTone
}

var (
	kubaiCacheMu sync.RWMutex
	kubaiCache   = make(map[svgCacheKey]*ui.SVG)
)

// allKubaiIconNames returns the sorted list of all embedded Kubai Duotone icons.
func allKubaiIconNames() []string {
	entries, err := fs.ReadDir(kubaiIconsFS, "assets/icons")
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".svg") {
			continue
		}
		names = append(names, strings.TrimSuffix(e.Name(), ".svg"))
	}
	sort.Strings(names)
	return names
}

// buildKubaiSVG rewrites Kubai's CSS var(--kd-b, color-mix(...)) and
// currentColor declarations into explicit SVG attributes that MyGo's native
// vector SVG renderer draws in true dual-tone on Retina displays, while
// leaving luminance <mask> definitions untouched.
func buildKubaiSVG(name string, tone iconTone) ([]byte, error) {
	raw, err := kubaiIconsFS.ReadFile("assets/icons/" + name + ".svg")
	if err != nil {
		return nil, fmt.Errorf("read kubai icon %q: %w", name, err)
	}
	spec, ok := kubaiToneSpecs[tone]
	if !ok {
		spec = kubaiToneSpecs[toneSlate]
	}

	s := string(raw)
	s = strings.ReplaceAll(s, kubaiFillToken, fmt.Sprintf(`fill="%s" fill-opacity="%s"`, spec.secFill, spec.secOp))
	s = strings.ReplaceAll(s, kubaiStrokeToken, fmt.Sprintf(`stroke="%s"`, spec.secStroke))
	s = strings.ReplaceAll(s, `var(--ki-b, currentColor)`, spec.primary)
	s = strings.ReplaceAll(s, `currentColor`, spec.primary)
	return []byte(s), nil
}

// kubaiSVG returns a cached, pre-compiled *ui.SVG for the given Kubai Duotone
// icon and Halcyon tone. Never re-parses during view frames.
func kubaiSVG(name string, tone iconTone) *ui.SVG {
	key := svgCacheKey{name: name, tone: tone}
	kubaiCacheMu.RLock()
	if cached, ok := kubaiCache[key]; ok {
		kubaiCacheMu.RUnlock()
		return cached
	}
	kubaiCacheMu.RUnlock()

	data, err := buildKubaiSVG(name, tone)
	if err != nil {
		panic(err)
	}
	parsed, err := ui.ParseSVG(data)
	if err != nil {
		panic(fmt.Sprintf("parse kubai icon %q (tone %d): %v", name, tone, err))
	}

	kubaiCacheMu.Lock()
	kubaiCache[key] = parsed
	kubaiCacheMu.Unlock()
	return parsed
}

// DuotoneIcon renders an authentic Kubai Icons · Duotone vector icon at the
// requested logical size using ui.Image (preserving multi-layer fill/stroke
// duotone colors at Retina display scale).
func DuotoneIcon(c *ui.Context, name string, size float32, tone iconTone) ui.Element {
	return ui.Image(c, kubaiSVG(name, tone)).Size(size, size).Shrink(0)
}

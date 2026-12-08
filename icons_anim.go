package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

// iconAnimOpt configures event-triggered motion for AnimatedKubaiIcon.
type iconAnimOpt struct {
	// Trigger plays one animation cycle on each false -> true rising edge
	// (e.g. parent button hover or nav tab selection).
	Trigger bool
	// Pulse plays one animation cycle whenever its integer value changes
	// (e.g. click counter on sync or +250 ml hydration).
	Pulse int
	// Breathe enables a restrained continuous breathing cycle (used exclusively
	// for shield-alert while a safety red-line is active).
	Breathe bool
	// ForcedT, when > 0, renders the icon frozen at normalized progress t in (0,1)
	// for deterministic keyframe verification and unit testing.
	ForcedT float32
}

// iconLayer holds one pre-compiled single-layer *ui.SVG corresponding to a
// Kubai <g data-l="ID"> semantic group, preserving all <defs>/<mask>/transforms.
type iconLayer struct {
	id  string
	svg *ui.SVG
}

type splitIconEntry struct {
	vbSize float32
	layers []iconLayer
}

type layerPose struct {
	pivotX, pivotY float32 // in SVG viewBox coordinates (default center)
	tx, ty         float32 // translation in SVG viewBox units
	sx, sy         float32 // scale factors (identity = 1, 1)
	rotDeg         float32 // rotation in degrees around (pivotX, pivotY)
	opacity        float32 // opacity in [0, 1] (identity = 1)
}

func identityPose(vb float32) layerPose {
	c := vb / 2
	return layerPose{pivotX: c, pivotY: c, sx: 1, sy: 1, opacity: 1}
}

var (
	splitCacheMu sync.RWMutex
	splitCache   = make(map[svgCacheKey]*splitIconEntry)
)

// xmlNode is a minimal XML tree used once at init/first-use to slice a Kubai
// SVG cleanly along <g data-l="N"> boundaries without losing <defs>/<mask>.
type xmlNode struct {
	name     xml.Name
	attrs    []xml.Attr
	children []*xmlNode
	text     string
}

func (n *xmlNode) attr(local string) string {
	for _, a := range n.attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func parseXMLTree(raw []byte) (*xmlNode, error) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	var stack []*xmlNode
	var root *xmlNode

	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			node := &xmlNode{
				name:  t.Name,
				attrs: append([]xml.Attr(nil), t.Attr...),
			}
			if len(stack) == 0 {
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if len(stack) > 0 {
				if txt := strings.TrimSpace(string(t)); txt != "" {
					stack[len(stack)-1].text += txt
				}
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("empty svg root")
	}
	return root, nil
}

func collectLayerIDs(n *xmlNode, inDefs bool, out *[]string) {
	if n.name.Local == "defs" {
		return
	}
	if n.name.Local == "g" {
		if dl := n.attr("data-l"); dl != "" && dl != "all" {
			// Skip Kubai's hidden auxiliary stroke-dasharray layers (e.g. a0 with stroke-opacity="0").
			if n.attr("stroke-opacity") == "0" || n.attr("opacity") == "0" {
				return
			}
			*out = append(*out, dl)
			return
		}
	}
	for _, ch := range n.children {
		collectLayerIDs(ch, inDefs, out)
	}
}

// cloneKeepingLayer returns a pruned copy of n retaining <defs> and the exact
// ancestor chain (transforms, masks, clip-paths) leading to <g data-l="target">.
func cloneKeepingLayer(n *xmlNode, target string, insideTarget bool) (*xmlNode, bool) {
	if n.name.Local == "defs" {
		return n, false
	}
	if n.name.Local == "g" {
		if dl := n.attr("data-l"); dl != "" && dl != "all" {
			if dl == target {
				return n, true
			}
			return nil, false
		}
	}
	if insideTarget {
		return n, true
	}

	var kept []*xmlNode
	found := false
	for _, ch := range n.children {
		if ch.name.Local == "defs" {
			kept = append(kept, ch)
			continue
		}
		sub, ok := cloneKeepingLayer(ch, target, false)
		if ok && sub != nil {
			kept = append(kept, sub)
			found = true
		}
	}
	if !found && n.name.Local != "svg" {
		return nil, false
	}
	cp := &xmlNode{
		name:     n.name,
		attrs:    n.attrs,
		children: kept,
		text:     n.text,
	}
	return cp, found
}

func serializeXMLNode(buf *bytes.Buffer, n *xmlNode) {
	buf.WriteByte('<')
	buf.WriteString(n.name.Local)
	for _, a := range n.attrs {
		if a.Name.Local == "xmlns" && n.name.Local != "svg" {
			continue
		}
		buf.WriteByte(' ')
		if a.Name.Space != "" && a.Name.Local != "xmlns" {
			// Skip Go's expanded namespace URI on standard SVG attributes
			if a.Name.Space == "http://www.w3.org/2000/svg" {
				buf.WriteString(a.Name.Local)
			} else {
				buf.WriteString(a.Name.Local)
			}
		} else {
			buf.WriteString(a.Name.Local)
		}
		buf.WriteString(`="`)
		_ = xml.EscapeText(buf, []byte(a.Value))
		buf.WriteByte('"')
	}
	if len(n.children) == 0 && n.text == "" {
		buf.WriteString("/>")
		return
	}
	buf.WriteByte('>')
	if n.text != "" {
		_ = xml.EscapeText(buf, []byte(n.text))
	}
	for _, ch := range n.children {
		serializeXMLNode(buf, ch)
	}
	buf.WriteString("</")
	buf.WriteString(n.name.Local)
	buf.WriteByte('>')
}

func parseViewBoxSize(vb string) float32 {
	fields := strings.Fields(vb)
	if len(fields) == 4 {
		if w, err := strconv.ParseFloat(fields[2], 32); err == nil && w > 0 {
			return float32(w)
		}
	}
	return 16
}

// kubaiLayers returns the cached per-layer *ui.SVG set for (name, tone).
// Splitting and parsing happen at most once per (name, tone) pair — zero
// allocations or SVG re-parsing during 60/120fps animation playback.
func kubaiLayers(name string, tone iconTone) *splitIconEntry {
	key := svgCacheKey{name: name, tone: tone}
	splitCacheMu.RLock()
	if entry, ok := splitCache[key]; ok {
		splitCacheMu.RUnlock()
		return entry
	}
	splitCacheMu.RUnlock()

	raw, err := buildKubaiSVG(name, tone)
	if err != nil {
		panic(err)
	}
	root, err := parseXMLTree(raw)
	if err != nil {
		panic(fmt.Sprintf("parse xml for kubai icon %q: %v", name, err))
	}
	vbSize := parseViewBoxSize(root.attr("viewBox"))

	var ids []string
	collectLayerIDs(root, false, &ids)

	layers := make([]iconLayer, 0, len(ids))
	for _, id := range ids {
		pruned, ok := cloneKeepingLayer(root, id, false)
		if !ok || pruned == nil {
			continue
		}
		var buf bytes.Buffer
		serializeXMLNode(&buf, pruned)
		parsed, err := ui.ParseSVG(buf.Bytes())
		if err != nil {
			panic(fmt.Sprintf("parse split layer %q[%s] (tone %d): %v", name, id, tone, err))
		}
		layers = append(layers, iconLayer{id: id, svg: parsed})
	}
	if len(layers) == 0 {
		layers = append(layers, iconLayer{id: "0", svg: kubaiSVG(name, tone)})
	}

	entry := &splitIconEntry{vbSize: vbSize, layers: layers}
	splitCacheMu.Lock()
	splitCache[key] = entry
	splitCacheMu.Unlock()
	return entry
}

// --- Smooth Kubai Easing & Phase Curves ---

func clamp01(t float32) float32 {
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

func subPhase(t, start, end float32) float32 {
	if end <= start {
		return 1
	}
	return clamp01((t - start) / (end - start))
}

// cubicBezier1D evaluates a standard CSS cubic-bezier(x1, y1, x2, y2) curve.
func cubicBezier1D(t, x1, y1, x2, y2 float32) float32 {
	t = clamp01(t)
	if t == 0 || t == 1 {
		return t
	}
	ax := 3*x1 - 3*x2 + 1
	bx := 3*x2 - 6*x1
	cx := 3 * x1
	ay := 3*y1 - 3*y2 + 1
	by := 3*y2 - 6*y1
	cy := 3 * y1

	u := t
	for i := 0; i < 6; i++ {
		x := ((ax*u+bx)*u+cx)*u - t
		if math.Abs(float64(x)) < 1e-4 {
			break
		}
		dx := (3*ax*u+2*bx)*u + cx
		if math.Abs(float64(dx)) < 1e-5 {
			break
		}
		u -= x / dx
	}
	return ((ay*u+by)*u + cy) * u
}

// easeKubai matches Kubai's crisp signature deceleration cubic-bezier(0.22, 1, 0.36, 1).
func easeKubai(t float32) float32 {
	return cubicBezier1D(t, 0.22, 1.0, 0.36, 1.0)
}

// easeOvershoot matches Kubai's playful spring-settle cubic-bezier(0.34, 1.56, 0.64, 1).
func easeOvershoot(t float32) float32 {
	return cubicBezier1D(t, 0.34, 1.56, 0.64, 1.0)
}

// bell returns a smooth 0 -> 1 -> 0 envelope peaking at t = peak (e.g. 0.4).
func bell(t, peak float32) float32 {
	t = clamp01(t)
	if t <= 0 || t >= 1 {
		return 0
	}
	if t < peak {
		return easeKubai(t / peak)
	}
	return 1 - easeKubai((t-peak)/(1-peak))
}

// dampedWave returns a smooth 0 -> +1 -> -0.45 -> 0 oscillation that begins and
// ends strictly at 0 for natural swaying / rocking return.
func dampedWave(t float32) float32 {
	t = clamp01(t)
	if t <= 0 || t >= 1 {
		return 0
	}
	env := float32(math.Sin(math.Pi * float64(t)))
	osc := float32(math.Sin(2.0 * math.Pi * float64(t)))
	return env * osc
}

// iconDuration returns the tailored duration for each Kubai icon's animation.
func iconDuration(name string) time.Duration {
	switch name {
	case "hourglass":
		return 620 * time.Millisecond
	case "sun", "sync":
		return 560 * time.Millisecond
	case "moon-star", "flame", "chart-column-increasing", "route", "ladder":
		return 520 * time.Millisecond
	case "weight-scale", "share", "utensils", "egg", "dumbbell", "trash", "droplet", "hiking-boot", "download":
		return 480 * time.Millisecond
	case "shield-alert":
		return 540 * time.Millisecond
	case "plus", "x", "copy", "circle-check", "info", "eye-off", "folder-open":
		return 420 * time.Millisecond
	default:
		return 380 * time.Millisecond
	}
}

// evalIconAnim computes the exact 2D transform pose for layerID of icon name at
// normalized progress t in [0, 1]. At both t=0 and t=1, every icon strictly
// resolves back to its exact rest appearance (0 residual drift).
func evalIconAnim(name, layerID string, vb, t float32) layerPose {
	p := identityPose(vb)
	t = clamp01(t)
	if t <= 0 || t >= 1 {
		return p
	}

	switch name {
	// --- Top Floating Capsule Navigation (4 icons) ---
	case "sun":
		switch layerID {
		case "0": // center sun disc gentle elastic pop
			b := bell(t, 0.38)
			p.sx = 1 + 0.16*b
			p.sy = 1 + 0.16*b
		case "1": // cardinal rays smooth 45° clockwise rotation (90° symmetric)
			p.rotDeg = 45 * easeKubai(t)
		case "2": // diagonal rays staggered 45° rotation + micro flare
			u := subPhase(t, 0.08, 1.0)
			b := bell(u, 0.45)
			p.rotDeg = 45 * easeKubai(u)
			p.sx = 1 + 0.08*b
			p.sy = 1 + 0.08*b
		}

	case "chart-column-increasing":
		p.pivotY = 14
		var u float32
		switch layerID {
		case "0":
			p.pivotX = 3.6
			u = subPhase(t, 0.00, 0.68)
		case "1":
			p.pivotX = 8.0
			u = subPhase(t, 0.14, 0.84)
		case "2":
			p.pivotX = 12.3
			u = subPhase(t, 0.28, 1.00)
		}
		if u > 0 && u < 1 {
			// Dip quickly then spring upward past 1.0 and settle cleanly at 1.0
			if u < 0.22 {
				k := easeKubai(u / 0.22)
				p.sy = 1 - 0.52*k
			} else {
				k := easeOvershoot((u - 0.22) / 0.78)
				p.sy = 0.48 + 0.52*k
			}
		}

	case "utensils":
		w := dampedWave(t)
		b := bell(t, 0.42)
		switch layerID {
		case "0": // fork tilts counter-clockwise then settles
			p.pivotX, p.pivotY = 4.5, 13.0
			p.rotDeg = -14 * w
			p.ty = -0.8 * b
		case "1": // knife tilts clockwise counter-phase
			p.pivotX, p.pivotY = 11.5, 13.0
			p.rotDeg = 14 * w
			p.ty = -0.8 * b
		}

	case "hourglass":
		// Graceful 180° clockwise flip (symmetrical caps + glass) with sand shift
		rot := 180 * easeOvershoot(subPhase(t, 0.0, 0.88))
		if t > 0.88 {
			// Ensure smooth clamp to exact 180° at end
			k := easeKubai((t - 0.88) / 0.12)
			rot = rot*(1-k) + 180*k
		}
		p.rotDeg = rot
		if layerID == "2" {
			b := bell(t, 0.55)
			p.opacity = 1 - 0.28*b
			p.sy = 1 - 0.10*b
		}

	// --- Top Bar Tools & Frequent Actions ---
	case "sync":
		switch layerID {
		case "0", "2": // twin arcs
			p.rotDeg = 360 * easeKubai(t)
		case "1", "3": // twin arrowheads slight trailing phase
			u := subPhase(t, 0.05, 1.0)
			b := bell(t, 0.45)
			p.rotDeg = 360 * easeKubai(u)
			p.sx = 1 + 0.07*b
			p.sy = 1 + 0.07*b
		}

	case "share":
		switch layerID {
		case "0": // rounded base tray stays grounded with gentle catch recoil
			p.pivotX, p.pivotY = 7.0, 13.5
			b := bell(t, 0.35)
			p.sy = 1 - 0.07*b
			p.sx = 1 + 0.05*b
		case "1", "2": // arrow stem + head leap gracefully up-right then settle
			u := subPhase(t, 0.04, 0.96)
			b := bell(u, 0.38)
			p.tx = 1.4 * b
			p.ty = -2.2 * b
			if layerID == "2" {
				p.sx = 1 + 0.10*b
				p.sy = 1 + 0.10*b
			}
		}

	case "droplet":
		// Water drop squash & stretch elastic bounce from base
		p.pivotX, p.pivotY = 8.0, 13.5
		var sx, sy, ty float32 = 1, 1, 0
		if t < 0.26 {
			k := easeKubai(t / 0.26)
			sx = 1 + 0.16*k
			sy = 1 - 0.15*k
		} else if t < 0.62 {
			k := easeKubai((t - 0.26) / 0.36)
			sx = 1.16 - 0.25*k
			sy = 0.85 + 0.28*k
			ty = -1.3 * float32(math.Sin(math.Pi*float64(k)))
		} else {
			k := easeKubai((t - 0.62) / 0.38)
			sx = 0.91 + 0.09*k
			sy = 1.13 - 0.13*k
		}
		if layerID == "1" {
			// Inner specular arc trails gently
			p.sx = 1 + (sx-1)*0.75
			p.sy = 1 + (sy-1)*0.75
			p.ty = ty * 0.85
		} else {
			p.sx, p.sy, p.ty = sx, sy, ty
		}

	case "flame":
		// Outer & inner flame counter-phase organic flicker from base
		p.pivotX, p.pivotY = 8.0, 14.0
		w := dampedWave(t)
		b := bell(t, 0.42)
		switch layerID {
		case "0":
			p.rotDeg = -7.5 * w
			p.sy = 1 + 0.09*b
			p.sx = 1 - 0.04*b
		case "1":
			p.rotDeg = 11.0 * w
			p.sy = 1 + 0.15*b
			p.ty = -0.4 * b
		}

	// --- Semantic KPI & Section Micro-Icons ---
	case "hiking-boot":
		// Stride lift from heel then confident foot plant
		p.pivotX, p.pivotY = 4.5, 13.0
		b := bell(t, 0.38)
		p.rotDeg = -13 * b
		p.ty = -1.3 * b

	case "route":
		switch layerID {
		case "0": // path subtle breath
			p.opacity = 1 - 0.22*bell(t, 0.5)
		case "1": // origin pin pops first
			p.pivotX, p.pivotY = 4.0, 12.0
			b := bell(subPhase(t, 0.0, 0.58), 0.42)
			p.sx = 1 + 0.28*b
			p.sy = 1 + 0.28*b
		case "2": // destination pin pops second
			p.pivotX, p.pivotY = 12.0, 4.0
			b := bell(subPhase(t, 0.34, 1.0), 0.42)
			p.sx = 1 + 0.28*b
			p.sy = 1 + 0.28*b
		}

	case "ladder":
		// Climbing pulse climbing rung by rung from bottom (L3) to top (L1)
		switch layerID {
		case "3":
			b := bell(subPhase(t, 0.00, 0.52), 0.4)
			p.ty = -0.9 * b
			p.sx = 1 + 0.12*b
		case "2":
			b := bell(subPhase(t, 0.22, 0.74), 0.4)
			p.ty = -0.9 * b
			p.sx = 1 + 0.12*b
		case "1":
			b := bell(subPhase(t, 0.44, 1.00), 0.4)
			p.ty = -0.9 * b
			p.sx = 1 + 0.12*b
		}

	case "egg":
		if layerID == "0" { // egg gently rocks inside grounded cup
			p.pivotX, p.pivotY = 8.0, 9.5
			p.rotDeg = -13 * dampedWave(t)
			p.ty = -0.5 * bell(t, 0.4)
		}

	case "dumbbell":
		b := bell(t, 0.40)
		w := dampedWave(t)
		p.ty = -1.5 * b
		p.rotDeg = -5 * w
		if layerID == "1" {
			p.sy = 1 + 0.09*b
		}

	case "weight-scale":
		switch layerID {
		case "2": // dial needle sweeps then settles
			p.pivotX, p.pivotY = 8.0, 7.0
			p.rotDeg = -32 * dampedWave(t)
		default:
			b := bell(t, 0.4)
			p.sy = 1 - 0.04*b
		}

	case "moon-star":
		switch layerID {
		case "0": // crescent moon gently cradles
			p.pivotX, p.pivotY = 7.5, 9.0
			p.rotDeg = -10 * dampedWave(t)
		case "1": // star twinkles & subtly rotates
			p.pivotX, p.pivotY = 11.0, 5.2
			b := bell(t, 0.42)
			p.sx = 1 + 0.28*b
			p.sy = 1 + 0.28*b
			p.rotDeg = 22 * b
			p.opacity = 1 - 0.18*bell(t, 0.75)
		}

	// --- Utility & Action Controls ---
	case "trash":
		// Lid hinges cleanly open ~20° around left hinge while body stays still
		if layerID == "0" {
			p.pivotX, p.pivotY = 3.0, 3.6
			b := bell(t, 0.36)
			p.rotDeg = -20 * b
			p.ty = -0.9 * b
		}

	case "arrow-up-right":
		// Crisp diagonal probe up-right then rebound
		b := bell(t, 0.38)
		p.tx = 2.6 * b
		p.ty = -2.6 * b

	case "plus", "x":
		// Crisp 90° clockwise rotation (90° symmetric -> seamless at t=1)
		b := bell(t, 0.45)
		p.rotDeg = 90 * easeKubai(t)
		p.sx = 1 + 0.09*b
		p.sy = 1 + 0.09*b

	case "minus":
		b := bell(t, 0.40)
		p.sx = 1 - 0.18*b

	case "chevron-down":
		b := bell(t, 0.42)
		p.ty = 2.4 * b

	case "download":
		switch layerID {
		case "0": // tray gentle catch
			p.pivotX, p.pivotY = 8.0, 13.0
			b := bell(subPhase(t, 0.25, 0.85), 0.4)
			p.sy = 1 - 0.08*b
		case "1": // arrow drops into tray
			b := bell(subPhase(t, 0.0, 0.9), 0.42)
			p.ty = 2.2 * b
		}

	case "copy":
		if layerID == "1" { // front page nudges gently down-left then snaps back
			b := bell(t, 0.40)
			p.tx = -1.4 * b
			p.ty = 1.4 * b
		}

	case "circle-check":
		switch layerID {
		case "0":
			b := bell(t, 0.40)
			p.sx = 1 + 0.10*b
			p.sy = 1 + 0.10*b
		case "1":
			b := bell(subPhase(t, 0.10, 1.0), 0.40)
			p.sx = 1 + 0.22*b
			p.sy = 1 + 0.22*b
		}

	case "info":
		switch layerID {
		case "1":
			p.ty = -0.6 * bell(t, 0.45)
		case "2":
			p.ty = -1.5 * bell(subPhase(t, 0.05, 0.90), 0.36)
		}

	case "eye-off":
		switch layerID {
		case "0", "1":
			b := bell(t, 0.42)
			p.sy = 1 - 0.24*b
		case "2":
			b := bell(t, 0.42)
			p.tx = 0.6 * b
			p.ty = 0.6 * b
		}

	case "folder-open":
		if layerID == "1" {
			p.pivotX, p.pivotY = 8.0, 13.5
			b := bell(t, 0.42)
			p.sy = 1 - 0.16*b
			p.ty = 0.4 * b
		}

	case "shield-alert":
		b := bell(t, 0.45)
		switch layerID {
		case "0":
			p.sx = 1 + 0.07*b
			p.sy = 1 + 0.07*b
		case "1", "2":
			p.ty = -0.9 * b
			p.sx = 1 + 0.12*b
			p.sy = 1 + 0.12*b
		}
	}

	return p
}

type iconAnimState struct {
	gen         int
	prevTrigger bool
	prevPulse   int
	initialized bool
	lastBreathe time.Time
}

// AnimatedKubaiIcon renders an authentic Kubai Icons · Duotone (or unframed
// Line) vector icon with zero-allocation per-layer 2D animations.
//
// At rest (t = 0) it renders the exact single composite *ui.SVG for 100%
// visual fidelity with v10 and minimal GPU draw overhead. On hover, click,
// selection, or restrained red-line breathing, each pre-compiled <g data-l="N">
// layer animates smoothly around its semantic pivot.
func AnimatedKubaiIcon(c *ui.Context, name string, size float32, tone iconTone, opt iconAnimOpt) ui.Element {
	box := ui.Box(c).Size(size, size).Shrink(0)
	st := ui.Local(box, "k-anim", func() iconAnimState { return iconAnimState{} })

	if !st.initialized {
		st.prevTrigger = opt.Trigger
		st.prevPulse = opt.Pulse
		st.initialized = true
	} else {
		if opt.Trigger && !st.prevTrigger {
			st.gen++
		}
		if opt.Pulse != st.prevPulse {
			st.gen++
		}
		st.prevTrigger = opt.Trigger
		st.prevPulse = opt.Pulse
	}

	// Restrained gentle breathing solely for active safety red-line icons.
	if opt.Breathe {
		const period = 2400 * time.Millisecond
		now := time.Now()
		if st.lastBreathe.IsZero() {
			st.lastBreathe = now
			st.gen++
			c.After(period)
		} else if elapsed := now.Sub(st.lastBreathe); elapsed >= period {
			st.lastBreathe = now
			st.gen++
			c.After(period)
		} else {
			c.After(period - elapsed)
		}
	} else {
		st.lastBreathe = time.Time{}
	}

	// Always register AnimateTo("t", float32(st.gen)) starting at gen=0 so the
	// very first rising edge (0 -> 1) smoothly interpolates instead of snapping.
	raw := box.AnimateTo("t", float32(st.gen), ui.Animation{
		Duration: iconDuration(name),
		Ease:     ui.Linear,
	})
	var t float32
	if opt.ForcedT > 0 && opt.ForcedT < 1 {
		t = opt.ForcedT
	} else if st.gen > 0 {
		t = raw - float32(st.gen-1)
	}

	// Idle fast-path: bit-identical to v10 static DuotoneIcon, single draw call.
	if t <= 0.002 || t >= 0.998 {
		box.Children(func() {
			ui.Image(c, kubaiSVG(name, tone)).Size(size, size)
		})
		return box
	}

	// Active multi-layer playback using pre-compiled cached per-layer SVGs.
	entry := kubaiLayers(name, tone)
	scale := size / entry.vbSize

	box.Children(func() {
		for _, layer := range entry.layers {
			pose := evalIconAnim(name, layer.id, entry.vbSize, t)
			el := ui.Image(c.Key("l-"+layer.id), layer.svg).
				Absolute().
				Top(0).
				Left(0).
				Size(size, size)
			if pose.pivotX != entry.vbSize/2 || pose.pivotY != entry.vbSize/2 {
				el.TransformOrigin(pose.pivotX/entry.vbSize, pose.pivotY/entry.vbSize)
			}
			if pose.sx != 1 || pose.sy != 1 {
				el.Scale(pose.sx, pose.sy)
			}
			if pose.rotDeg != 0 {
				el.Rotate(pose.rotDeg)
			}
			if pose.tx != 0 || pose.ty != 0 {
				el.Translate(pose.tx*scale, pose.ty*scale)
			}
			if pose.opacity < 0.999 {
				el.Opacity(pose.opacity)
			}
		}
	})
	return box
}

// renderAnimKeyframeSheetPNG renders a 2x Retina visual comparison sheet of
// representative per-layer animated Kubai Duotone icons at rest vs mid-motion
// keyframes (t = 0.00 / 0.30 / 0.55 / 1.00) to verify crispness and zero drift.
func renderAnimKeyframeSheetPNG() ([]byte, error) {
	type sample struct {
		name  string
		label string
		tone  iconTone
	}
	samples := []sample{
		{name: "sun", label: "sun · 外圈轻旋 + 核心微弹", tone: toneCobalt},
		{name: "chart-column-increasing", label: "chart · 三柱错峰生长", tone: toneCobalt},
		{name: "utensils", label: "utensils · 刀叉错相轻晃", tone: toneSlate},
		{name: "hourglass", label: "hourglass · 顺时针翻 180°", tone: toneCobalt},
		{name: "sync", label: "sync · 双弧分相旋 360°", tone: toneCobalt},
		{name: "share", label: "share · 底座稳 箭头跃出", tone: toneCobalt},
		{name: "droplet", label: "droplet · 水滴挤压回弹", tone: toneCobalt},
		{name: "flame", label: "flame · 内外焰错相起伏", tone: toneCobalt},
		{name: "trash", label: "trash · 桶盖铰链掀开 20°", tone: toneDanger},
		{name: "moon-star", label: "moon-star · 月摆星微闪", tone: toneSlate},
	}
	frames := []struct {
		lbl string
		t   float32
	}{
		{lbl: "静止 0.00", t: 0.0},
		{lbl: "起势 0.30", t: 0.30},
		{lbl: "中段 0.55", t: 0.55},
		{lbl: "归位 1.00", t: 1.0},
	}

	const (
		w = 980
		h = 620
	)
	img := ui.Render(func(c *ui.Context) {
		c.SetTheme(halcyonTheme())
		ui.Column(c).Fill().Background(colPage).Padding(24, 28).Gap(14).Children(func() {
			ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, "Halcyon · 逐层动态 Kubai Duotone Icon 关键帧验收").
					Font(fontSans).FontSize(17).FontWeight(600).TextColor(ink1).SingleLine()
				ui.Text(c, "2x Retina · Per-Layer <g data-l=\"N\"> · Zero Drift").
					Font(fontSans).FontSize(11).TextColor(ink3).SingleLine()
			})

			// Two side-by-side columns of 5 icons each
			ui.Grid(c).Columns(2).Gap(16).Grow(1).Children(func() {
				for colIdx := 0; colIdx < 2; colIdx++ {
					start := colIdx * 5
					end := start + 5
					ui.Column(c).Radius(14).Background(ui.RGBA(255, 255, 255, 0.78)).Border(1, colLine).Padding(14, 18).Gap(8).Children(func() {
						// Column frame headers
						ui.Grid(c).ColumnTracks(ui.Fr(2.1), ui.Fr(1), ui.Fr(1), ui.Fr(1), ui.Fr(1)).AlignItems(ui.Center).Padding(0, 0, 8, 0).BorderWidth(0, 0, 1, 0).BorderColor(colLine).Children(func() {
							ui.Text(c, "图标逐层编排").Font(fontSans).FontSize(10.5).FontWeight(600).TextColor(ink3).SingleLine()
							for _, fr := range frames {
								ui.Box(c).Center().Children(func() {
									ui.Text(c, fr.lbl).Font(fontSans).FontSize(10).FontFeatures("tnum").TextColor(ink3).SingleLine()
								})
							}
						})

						for i := start; i < end; i++ {
							s := samples[i]
							ui.Grid(c.Key(fmt.Sprintf("kf-%d", i))).
								ColumnTracks(ui.Fr(2.1), ui.Fr(1), ui.Fr(1), ui.Fr(1), ui.Fr(1)).
								AlignItems(ui.Center).
								Padding(8, 0).
								Children(func() {
									ui.Text(c, s.label).Font(fontSans).FontSize(11.5).FontWeight(500).TextColor(ink2).SingleLine()
									for fi, fr := range frames {
										cellBg := ui.Transparent
										if fi == 1 || fi == 2 {
											cellBg = ui.RGBA(74, 120, 212, 0.055)
										}
										ui.Box(c.Key(fmt.Sprintf("cell-%d-%d", i, fi))).
											Size(48, 48).
											Radius(10).
											Background(cellBg).
											Center().
											Children(func() {
												AnimatedKubaiIcon(c.Key("ic"), s.name, 26, s.tone, iconAnimOpt{ForcedT: fr.t})
											})
									}
								})
							if i < end-1 {
								FaintHairline(c)
							}
						}
					})
				}
			})
		})
	}, w, h, 2.0)

	var buf bytes.Buffer
	if err := encodePNG(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

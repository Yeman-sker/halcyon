package main

import (
	"os"
	"sync"

	"github.com/egoist/mygo/ui"

	"halcyon/internal/journal"
)

type photoVariant string

const (
	photoThumb photoVariant = "thumb" // 72×72 center-cropped square (@2x for 36×36 DIPs)
	photoFull  photoVariant = "full"  // up to 960px long edge, aspect-preserving
)

type photoCacheKey struct {
	absPath     string
	modTimeNano int64
	size        int64
	variant     photoVariant
}

type cachedPhoto struct {
	bm *ui.Bitmap
	w  int
	h  int
}

var (
	mealPhotoMu    sync.RWMutex
	mealPhotoCache = make(map[photoCacheKey]cachedPhoto)
)

// loadMealPhotoBitmap decodes, EXIF-orients, scales, and caches a meal photo
// keyed by (absPath, mtime, size, variant) for silky 60/120fps rendering.
func loadMealPhotoBitmap(journalPath, photoRef string, variant photoVariant) (*ui.Bitmap, int, int, bool) {
	abs := journal.ResolvePhotoPath(journalPath, photoRef)
	if abs == "" {
		return nil, 0, 0, false
	}
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		return nil, 0, 0, false
	}

	key := photoCacheKey{
		absPath:     abs,
		modTimeNano: info.ModTime().UnixNano(),
		size:        info.Size(),
		variant:     variant,
	}

	mealPhotoMu.RLock()
	if hit, ok := mealPhotoCache[key]; ok {
		mealPhotoMu.RUnlock()
		return hit.bm, hit.w, hit.h, true
	}
	mealPhotoMu.RUnlock()

	img, err := journal.DecodeOrientedImage(abs)
	if err != nil {
		return nil, 0, 0, false
	}
	if variant == photoThumb {
		img = journal.CropCenterSquare(img, 96)
	} else {
		img = journal.ResizeMaxEdge(img, 960)
	}
	bm := ui.NewBitmap(img)
	entry := cachedPhoto{bm: bm, w: img.Bounds().Dx(), h: img.Bounds().Dy()}

	mealPhotoMu.Lock()
	if len(mealPhotoCache) > 128 {
		clear(mealPhotoCache)
	}
	mealPhotoCache[key] = entry
	mealPhotoMu.Unlock()
	return entry.bm, entry.w, entry.h, true
}

// fitContain computes aspect-preserving (w, h) fitting inside (maxW, maxH).
func fitContain(srcW, srcH int, maxW, maxH float32) (float32, float32) {
	if srcW <= 0 || srcH <= 0 || maxW <= 0 || maxH <= 0 {
		return maxW, maxH
	}
	sw, sh := float32(srcW), float32(srcH)
	scale := min(maxW/sw, maxH/sh)
	return sw * scale, sh * scale
}

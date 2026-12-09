package journal

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeJPEGWithExifOrientation builds a valid JPEG with an APP1 EXIF Orientation tag.
func makeJPEGWithExifOrientation(t *testing.T, img image.Image, orient uint16) []byte {
	t.Helper()
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	b := raw.Bytes()
	if len(b) < 2 || b[0] != 0xFF || b[1] != 0xD8 {
		t.Fatalf("invalid jpeg SOI")
	}

	// Build minimal little-endian TIFF IFD0 with 1 entry (tag 0x0112 Orientation).
	var tiff bytes.Buffer
	tiff.WriteString("II")
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(42))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(8))      // IFD0 offset
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(1))      // 1 entry
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0x0112)) // Orientation
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(3))      // SHORT
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(1))      // count
	_ = binary.Write(&tiff, binary.LittleEndian, orient)         // value
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0))      // padding
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(0))      // next IFD

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	var out bytes.Buffer
	out.Write([]byte{0xFF, 0xD8, 0xFF, 0xE1})
	_ = binary.Write(&out, binary.BigEndian, uint16(len(payload)+2))
	out.Write(payload)
	out.Write(b[2:])
	return out.Bytes()
}

func TestArchiveMealPhotoExifOrientationAndResize(t *testing.T) {
	tmp := t.TempDir()
	journalPath := filepath.Join(tmp, "halcyon-journal.json")

	// Create a raw 1800×1200 landscape image with a bright blue patch on the LEFT side (x < 400).
	// With EXIF Orientation=6 (rotate 90° CW), the left side rotates to the TOP,
	// and the upright output becomes 1200×1800 -> scaled to 853×1280!
	src := image.NewRGBA(image.Rect(0, 0, 1800, 1200))
	for y := 0; y < 1200; y++ {
		for x := 0; x < 1800; x++ {
			if x < 400 {
				src.SetRGBA(x, y, color.RGBA{R: 74, G: 120, B: 212, A: 255})
			} else {
				src.SetRGBA(x, y, color.RGBA{R: 242, G: 239, B: 233, A: 255})
			}
		}
	}
	exifJPG := makeJPEGWithExifOrientation(t, src, 6)
	if got := ParseJPEGExifOrientation(exifJPG); got != 6 {
		t.Fatalf("ParseJPEGExifOrientation = %d, want 6", got)
	}

	srcPath := filepath.Join(tmp, "iphone-portrait.jpg")
	if err := os.WriteFile(srcPath, exifJPG, 0o600); err != nil {
		t.Fatal(err)
	}

	rel, err := ArchiveMealPhoto(journalPath, "2026-12-09", "m-123", 1, srcPath)
	if err != nil {
		t.Fatalf("ArchiveMealPhoto failed: %v", err)
	}
	if rel != "meal-photos/2026-12-09/m-123-1.jpg" {
		t.Fatalf("unexpected relative path: %q", rel)
	}
	abs := ResolvePhotoPath(journalPath, rel)
	if !strings.HasSuffix(abs, filepath.FromSlash(rel)) {
		t.Fatalf("ResolvePhotoPath mismatch: %q", abs)
	}
	if absPath := ResolvePhotoPath(journalPath, "/tmp/already-abs.jpg"); absPath != "/tmp/already-abs.jpg" {
		t.Fatalf("ResolvePhotoPath altered absolute path: %q", absPath)
	}

	// Verify archived JPEG is upright portrait with long edge == 1280 and blue patch at TOP!
	archived, err := DecodeOrientedImage(abs)
	if err != nil {
		t.Fatalf("decode archived jpeg: %v", err)
	}
	w, h := archived.Bounds().Dx(), archived.Bounds().Dy()
	if h != 1280 || w != 853 {
		t.Fatalf("archived dimensions = %dx%d, want 853x1280", w, h)
	}
	topPx := archived.RGBAAt(w/2, 40)
	botPx := archived.RGBAAt(w/2, h-40)
	if topPx.B < 170 || topPx.R > 120 {
		t.Fatalf("expected blue patch rotated to TOP after EXIF=6, got %v", topPx)
	}
	if botPx.R < 210 || botPx.G < 210 {
		t.Fatalf("expected ivory background at BOTTOM after EXIF=6, got %v", botPx)
	}
}

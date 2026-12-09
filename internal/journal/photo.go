package journal

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	// MaxArchivedPhotoEdge caps the long edge of archived meal photos at 1280px.
	MaxArchivedPhotoEdge = 1280
	// ArchivedPhotoJPEGQuality balances crisp food detail with lean iCloud sync size.
	ArchivedPhotoJPEGQuality = 85
)

// ResolvePhotoPath converts a stored photo reference (preferring relative paths
// under the HealthSync journal directory) into an absolute filesystem path.
func ResolvePhotoPath(journalPath, photoRef string) string {
	ref := strings.TrimSpace(photoRef)
	if ref == "" {
		return ""
	}
	if filepath.IsAbs(ref) {
		return ref
	}
	return filepath.Join(filepath.Dir(journalPath), filepath.FromSlash(ref))
}

// ParseJPEGExifOrientation reads the EXIF Orientation tag (1..8) from raw JPEG
// bytes, returning 1 when not a JPEG or when no orientation tag is present.
func ParseJPEGExifOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		for i < len(data) && data[i] == 0xFF {
			i++
		}
		if i >= len(data) {
			return 1
		}
		marker := data[i]
		i++
		if marker == 0xD9 || marker == 0xDA {
			return 1 // EOI or SOS
		}
		if i+2 > len(data) {
			return 1
		}
		segLen := int(binary.BigEndian.Uint16(data[i : i+2]))
		if segLen < 2 || i+segLen > len(data) {
			return 1
		}
		if marker == 0xE1 && segLen > 8 {
			seg := data[i+2 : i+segLen]
			if bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
				return parseTIFFOrientation(seg[6:])
			}
		}
		i += segLen
	}
	return 1
}

func parseTIFFOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	if bo.Uint16(tiff[2:4]) != 42 {
		return 1
	}
	ifdOff := int(bo.Uint32(tiff[4:8]))
	if ifdOff < 8 || ifdOff+2 > len(tiff) {
		return 1
	}
	numEntries := int(bo.Uint16(tiff[ifdOff : ifdOff+2]))
	for e := 0; e < numEntries; e++ {
		off := ifdOff + 2 + e*12
		if off+12 > len(tiff) {
			break
		}
		tag := bo.Uint16(tiff[off : off+2])
		if tag == 0x0112 {
			typ := bo.Uint16(tiff[off+2 : off+4])
			cnt := bo.Uint32(tiff[off+4 : off+8])
			if typ == 3 && cnt >= 1 {
				val := int(bo.Uint16(tiff[off+8 : off+10]))
				if val >= 1 && val <= 8 {
					return val
				}
			}
			return 1
		}
	}
	return 1
}

// ApplyExifOrientation converts src to an upright *image.RGBA according to the
// EXIF Orientation tag (1..8).
func ApplyExifOrientation(src image.Image, orient int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), src, b.Min, draw.Src)

	if orient <= 1 || orient > 8 {
		return rgba
	}

	dstW, dstH := w, h
	if orient >= 5 {
		dstW, dstH = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch orient {
			case 2: // flip horizontal
				dx, dy = w-1-x, y
			case 3: // rotate 180
				dx, dy = w-1-x, h-1-y
			case 4: // flip vertical
				dx, dy = x, h-1-y
			case 5: // transpose
				dx, dy = y, x
			case 6: // rotate 90 CW (standard iPhone portrait)
				dx, dy = h-1-y, x
			case 7: // transverse
				dx, dy = h-1-y, w-1-x
			case 8: // rotate 270 CW (90 CCW)
				dx, dy = y, w-1-x
			default:
				dx, dy = x, y
			}
			sOff := y*rgba.Stride + x*4
			dOff := dy*dst.Stride + dx*4
			copy(dst.Pix[dOff:dOff+4], rgba.Pix[sOff:sOff+4])
		}
	}
	return dst
}

// DecodeOrientedImage loads a JPEG/PNG/GIF/WebP file and returns an upright
// *image.RGBA with any JPEG EXIF orientation already applied.
func DecodeOrientedImage(path string) (*image.RGBA, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode image %s: %w", filepath.Base(path), err)
	}
	orient := ParseJPEGExifOrientation(raw)
	return ApplyExifOrientation(img, orient), nil
}

// ResizeMaxEdge scales src proportionally so its longest edge is at most maxEdge.
func ResizeMaxEdge(src *image.RGBA, maxEdge int) *image.RGBA {
	if src == nil || maxEdge <= 0 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	longEdge := max(w, h)
	if longEdge <= maxEdge {
		return src
	}
	scale := float64(maxEdge) / float64(longEdge)
	nw := max(1, int(math.Round(float64(w)*scale)))
	nh := max(1, int(math.Round(float64(h)*scale)))
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
	return dst
}

// CropCenterSquare center-crops src to a square and scales cleanly to size×size.
func CropCenterSquare(src *image.RGBA, size int) *image.RGBA {
	if src == nil || size <= 0 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := min(w, h)
	sx := b.Min.X + (w-side)/2
	sy := b.Min.Y + (h-side)/2
	cropRect := image.Rect(sx, sy, sx+side, sy+side)

	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, cropRect, draw.Over, nil)
	return dst
}

// ArchiveMealPhoto decodes srcPath with EXIF orientation correction, scales its
// long edge to <= 1280px, encodes high-quality JPEG (q85), atomically saves to
// <journalDir>/meal-photos/<dateStr>/<mealID>-<index>.jpg, and returns the
// portable slash-separated path relative to <journalDir>.
func ArchiveMealPhoto(journalPath, dateStr, mealID string, index int, srcPath string) (string, error) {
	img, err := DecodeOrientedImage(srcPath)
	if err != nil {
		return "", err
	}
	resized := ResizeMaxEdge(img, MaxArchivedPhotoEdge)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: ArchivedPhotoJPEGQuality}); err != nil {
		return "", fmt.Errorf("encode meal photo jpeg: %w", err)
	}

	baseDir := filepath.Dir(journalPath)
	relDir := filepath.Join("meal-photos", dateStr)
	absDir := filepath.Join(baseDir, relDir)
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return "", err
	}

	filename := fmt.Sprintf("%s-%d.jpg", sanitizePhotoToken(mealID), index)
	dst := filepath.Join(absDir, filename)

	tmp, err := os.CreateTemp(absDir, ".meal-photo-*.tmp")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return "", err
	}
	cleanup = false

	return filepath.ToSlash(filepath.Join(relDir, filename)), nil
}

func sanitizePhotoToken(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "meal"
	}
	return b.String()
}

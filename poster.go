package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"halcyon/internal/poster"
)

type posterData = poster.Data

func renderPosterPNG(d posterData) (*image.RGBA, []byte, error) {
	return poster.RenderPNG(d)
}

func encodePNG(w *bytes.Buffer, img *image.RGBA) error {
	return png.Encode(w, img)
}

// copyPosterToClipboard places the rendered PNG onto the macOS system clipboard
// so the user can paste (⌘V) directly into WeChat, Xiaohongshu, X, or Messages.
func copyPosterToClipboard(pngBytes []byte) error {
	data := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes)))
	return mygo.Clipboard.Write(data)
}

// savePosterToDesktop atomically saves the share poster PNG to ~/Desktop/Halcyon-YYYY-MM-DD.png.
func savePosterToDesktop(dateISO string, pngBytes []byte) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	safeDate := strings.TrimSpace(dateISO)
	if safeDate == "" {
		safeDate = "today"
	}
	dst := filepath.Join(home, "Desktop", fmt.Sprintf("Halcyon-%s.png", safeDate))
	if err := poster.WriteFileAtomic(dst, pngBytes, 0o644); err != nil {
		return "", err
	}
	return dst, nil
}

func revealInFinder(path string) {
	if path == "" {
		return
	}
	_ = exec.Command("open", "-R", path).Start()
}

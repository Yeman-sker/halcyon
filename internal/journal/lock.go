package journal

import (
	"os"
	"path/filepath"
	"syscall"
)

// FileStamp summarizes the on-disk metadata of a file for lightweight polling.
type FileStamp struct {
	Exists          bool
	ModTimeUnixNano int64
	Size            int64
}

// StatFile returns the current FileStamp for path without creating or
// modifying any file.
func StatFile(path string) FileStamp {
	info, err := os.Stat(path)
	if err != nil {
		return FileStamp{}
	}
	return FileStamp{
		Exists:          true,
		ModTimeUnixNano: info.ModTime().UnixNano(),
		Size:            info.Size(),
	}
}

// withFileLock serializes read-modify-write and save operations across
// Halcyon GUI and halcyonctl using an advisory flock in the same directory.
func withFileLock(path string, fn func() error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	lockPath := filepath.Join(dir, "."+filepath.Base(path)+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	}()

	return fn()
}

package mise

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
)

// InstallsDir is where mise keeps the tool versions it installed.
//
// MISE_DATA_DIR moves the whole data folder, which is what tests (and users
// with a small system drive) set.
func InstallsDir() string {
	if dir := os.Getenv("MISE_DATA_DIR"); dir != "" {
		return filepath.Join(dir, "installs")
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		return filepath.Join(local, "mise", "installs")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "mise", "installs")
}

// DirSize adds up the bytes of every regular file under root.
//
// It stops when ctx ends, and unreadable entries count as zero: a size readout
// is not worth failing a whole screen over.
func DirSize(ctx context.Context, root string) (int64, error) {
	if root == "" {
		return 0, nil
	}
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}

	var total int64
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil // skip what cannot be read
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return total, err
	}
	return total, nil
}

package probe

import (
	"os"
	"path/filepath"
)

func ValidWorkdir(dir string) (
	clean string,
	err error,
) {
	if dir == "" || !filepath.IsAbs(dir) {
		return "", ErrInvalidWorkdir
	}
	clean = filepath.Clean(dir)
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return "", ErrInvalidWorkdir
	}
	return clean, nil
}

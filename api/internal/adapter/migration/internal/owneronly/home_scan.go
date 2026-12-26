package owneronly

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/location"
)

type homeScan struct {
	Open      []walkEntry
	Checkouts []string
}

func ScanHome(
	root *os.Root,
	w *HomeWalk,
) (
	scan homeScan,
	err error,
) {
	err = fs.WalkDir(root.FS(), ".", func(
		rel string,
		d fs.DirEntry,
		err error,
	) error {
		return scan.visit(root, w, rel, d, err)
	})
	if err != nil {
		return homeScan{}, fmt.Errorf("owner-only: %w", err)
	}
	return scan, nil
}

func (s *homeScan) visit(
	root *os.Root,
	w *HomeWalk,
	rel string,
	d fs.DirEntry,
	err error,
) (
	failure error,
) {
	if err != nil {
		return w.skip(rel, err)
	}
	if d.IsDir() && isCheckout(root, rel, d.Name()) {
		if strings.HasPrefix(rel, location.ProjectsDir+string(filepath.Separator)) {
			s.Checkouts = append(s.Checkouts, rel)
		}
		return fs.SkipDir
	}
	if !d.IsDir() && !d.Type().IsRegular() {
		return nil
	}
	info, err := d.Info()
	if err != nil {
		return w.skip(rel, err)
	}
	if perm := info.Mode().Perm(); perm&groupOtherBits != 0 {
		s.Open = append(s.Open, walkEntry{Rel: rel, perm: perm})
	}
	return nil
}

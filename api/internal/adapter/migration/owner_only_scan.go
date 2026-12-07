package migration

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type ownerOnlyScan struct {
	open      []ownerOnlyEntry
	checkouts []string
}

func scanHome(
	root *os.Root,
	w *ownerOnlyWalk,
) (
	scan ownerOnlyScan,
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
		return ownerOnlyScan{}, fmt.Errorf("owner-only: %w", err)
	}
	return scan, nil
}

func (s *ownerOnlyScan) visit(
	root *os.Root,
	w *ownerOnlyWalk,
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
		if strings.HasPrefix(rel, projectsDir+string(filepath.Separator)) {
			s.checkouts = append(s.checkouts, rel)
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
		s.open = append(s.open, ownerOnlyEntry{rel: rel, perm: perm})
	}
	return nil
}

package discard

import (
	"fmt"
	"path/filepath"

	discardplan "github.com/char2cs/crowbar/extensions/git/internal/discard/plan"
	"github.com/char2cs/crowbar/extensions/git/internal/discard/tree"
)

const strayLabel = "checkout %s"

func (s *discarding) strays(
	space string,
	root string,
) (
	tds []discardplan.Teardown,
	err error,
) {
	held, err := s.deps.Checkouts.Held(space, root)
	if err != nil {
		return nil, fmt.Errorf("discard: checkouts of %s: %w", root, err)
	}
	for _, kept := range held {
		label := fmt.Sprintf(strayLabel, filepath.Base(kept.Path))
		tds = append(tds, discardplan.Teardown{
			Folder: tree.Folder{Root: root, Path: kept.Path, Branch: label},
			Owned:  kept.Path,
		})
	}
	return tds, nil
}

func (s *discarding) dropStrays(
	space string,
	root string,
) error {
	held, err := s.deps.Checkouts.Held(space, root)
	if err != nil {
		return fmt.Errorf("discard: checkouts of %s: %w", root, err)
	}
	for _, kept := range held {
		if err = s.deps.Checkouts.Drop(space, kept); err != nil {
			return fmt.Errorf("discard: remove the checkout %s: %w", kept.Path, err)
		}
	}
	return nil
}

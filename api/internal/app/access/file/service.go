package file

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

func New(
	folders Folders,
	constraints Constraints,
	lister Lister,
	creator Creator,
	mover Mover,
	watcher Watcher,
) (
	access *Service,
) {
	return newService(folders, folders.Place, constraints, lister, creator, mover, watcher)
}

func NewSpace(
	folders Folders,
	constraints Constraints,
	lister Lister,
	creator Creator,
	mover Mover,
	watcher Watcher,
) (
	access *Service,
) {
	return newService(folders, folders.SpacePlace, constraints, lister, creator, mover, watcher)
}

func newService(
	folders Folders,
	resolve resolver,
	constraints Constraints,
	lister Lister,
	creator Creator,
	mover Mover,
	watcher Watcher,
) (
	access *Service,
) {
	return &Service{
		folders:     folders,
		resolve:     resolve,
		constraints: constraints,
		lister:      lister,
		creator:     creator,
		mover:       mover,
		watcher:     watcher,
		open:        newWatches(),
	}
}

type Service struct {
	folders     Folders
	resolve     resolver
	constraints Constraints
	lister      Lister
	creator     Creator
	mover       Mover
	watcher     Watcher
	open        *watches
}

func (s *Service) Tree(
	ctx context.Context,
	id string,
	dir string,
) (
	nodes []fileview.Node,
	err error,
) {
	place, err := s.place(ctx, id)
	if err != nil {
		return nil, err
	}
	found, err := s.lister.Tree(place.Root, dir)
	if err != nil {
		return nil, fmt.Errorf("file access: tree %s: %w", dir, err)
	}
	return nodesOf(found), nil
}

func (s *Service) CreateFile(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "create file", func(root string) error {
		return s.creator.CreateFile(root, path)
	})
}

func (s *Service) CreateDir(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "create dir", func(root string) error {
		return s.creator.CreateDir(root, path)
	})
}

func (s *Service) Copy(
	ctx context.Context,
	id string,
	source string,
	dest string,
) error {
	return s.write(ctx, id, "copy", func(root string) error {
		return s.mover.Copy(root, source, dest)
	})
}

func (s *Service) Rename(
	ctx context.Context,
	id string,
	oldPath string,
	newPath string,
) error {
	return s.write(ctx, id, "rename", func(root string) error {
		return s.mover.Rename(root, oldPath, newPath)
	})
}

func (s *Service) Delete(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "delete", func(root string) error {
		return s.mover.Delete(root, path)
	})
}

func (s *Service) Watch(
	ctx context.Context,
	id string,
	key string,
) error {
	place, err := s.place(ctx, id)
	if err != nil {
		return err
	}
	return s.issue(ctx, watch{key: key, root: place.Root, space: place.Space})
}

func (s *Service) Unwatch(
	key string,
) {
	s.watcher.Unwatch(key)
	s.open.remove(key)
}

func (s *Service) Reissue(
	ctx context.Context,
	space string,
) error {
	var failures []error
	for _, entry := range s.open.inSpace(space) {
		failures = append(failures, s.issue(ctx, entry))
	}
	return errors.Join(failures...)
}

func (s *Service) issue(
	ctx context.Context,
	entry watch,
) error {
	sources, err := s.folders.IgnoreSources(ctx, entry.space)
	if err != nil {
		return fmt.Errorf("file access: ignore patterns of space %s: %w", entry.space, err)
	}
	if err := s.watcher.Watch(entry.root, entry.key, excludeGlobs(), watchPatterns(entry.root, sources)); err != nil {
		return fmt.Errorf("file access: watch %s: %w", entry.key, err)
	}
	s.open.add(entry)
	return nil
}

func (s *Service) place(
	ctx context.Context,
	id string,
) (
	place Place,
	err error,
) {
	place, err = s.resolve(ctx, id)
	if err != nil {
		return Place{}, fmt.Errorf("file access: place of %s: %w", id, err)
	}
	return place, nil
}

func (s *Service) write(
	ctx context.Context,
	id string,
	op string,
	apply func(root string) error,
) error {
	place, err := s.place(ctx, id)
	if err != nil {
		return err
	}
	if err := s.checkWritable(ctx, place); err != nil {
		return err
	}
	if err := apply(place.Root); err != nil {
		return fmt.Errorf("file access: %s: %w", op, err)
	}
	return nil
}

func (s *Service) checkWritable(
	ctx context.Context,
	place Place,
) error {
	if place.Owner == "" {
		return nil
	}
	rules, err := s.constraints.Constraints(ctx, place.Owner, place.FolderKey)
	if err != nil {
		return fmt.Errorf("file access: constraints of %s: %w", place.Owner, err)
	}
	for _, rule := range rules {
		if rule.On == ruleOnFileWrite && rule.Effect == effectDeny {
			return fileview.Refused{Extension: place.Owner, Reason: rule.Reason}
		}
	}
	return nil
}

func excludeGlobs() (
	globs []string,
) {
	for _, name := range workbench.DefaultExcludeNames() {
		globs = append(globs, globAnyDepth+name)
	}
	return globs
}

func nodesOf(
	found []workbench.Node,
) (
	nodes []fileview.Node,
) {
	for _, n := range found {
		nodes = append(nodes, fileview.Node{
			Name:     n.Name,
			Path:     n.Path,
			Type:     string(n.Type),
			Children: nodesOf(n.Children),
		})
	}
	return nodes
}

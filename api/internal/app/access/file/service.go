package file

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/disk"
	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/port"
	"github.com/char2cs/crowbar/api/internal/app/access/file/internal/watching"
	"github.com/char2cs/crowbar/api/internal/app/model/fileview"
	folderplace "github.com/char2cs/crowbar/api/internal/domain/folder/place"
	workbench "github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

const (
	subscriber      = "access-files"
	spaceSubscriber = "access-space-files"
	rowSubscriber   = "access-row-files"
	ruleOnFileWrite = "file-write"
	effectDeny      = "deny"
)

func New(
	folders port.Folders,
	constraints port.Constraints,
	lister disk.Lister,
	creator disk.Creator,
	mover disk.Mover,
	watcher disk.Watcher,
) (
	access Access,
) {
	open := watching.NewWatches(folders, watcher, subscriber)
	return newService(folders.Place, constraints, lister, creator, mover, open)
}

func NewSpace(
	folders port.Folders,
	constraints port.Constraints,
	lister disk.Lister,
	creator disk.Creator,
	mover disk.Mover,
	watcher disk.Watcher,
) (
	access Access,
) {
	open := watching.NewWatches(folders, watcher, spaceSubscriber)
	return newService(folders.SpacePlace, constraints, lister, creator, mover, open)
}

func NewRow(
	rows port.Rows,
	folders port.Folders,
	constraints port.Constraints,
	lister disk.Lister,
	creator disk.Creator,
	mover disk.Mover,
	watcher disk.Watcher,
) (
	access Access,
) {
	open := watching.NewWatches(folders, watcher, rowSubscriber)
	return newService(rows.RowPlace, constraints, lister, creator, mover, open)
}

func newService(
	resolve resolver,
	constraints port.Constraints,
	lister disk.Lister,
	creator disk.Creator,
	mover disk.Mover,
	open watching.Watches,
) (
	access Access,
) {
	return &service{
		resolve:     resolve,
		constraints: constraints,
		lister:      lister,
		creator:     creator,
		mover:       mover,
		open:        open,
	}
}

type service struct {
	resolve     resolver
	constraints port.Constraints
	lister      disk.Lister
	creator     disk.Creator
	mover       disk.Mover
	open        watching.Watches
}

func (s *service) Tree(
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

func (s *service) CreateFile(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "create file", func(root string) error {
		return s.creator.CreateFile(root, path)
	})
}

func (s *service) CreateDir(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "create dir", func(root string) error {
		return s.creator.CreateDir(root, path)
	})
}

func (s *service) Copy(
	ctx context.Context,
	id string,
	source string,
	dest string,
) error {
	return s.write(ctx, id, "copy", func(root string) error {
		return s.mover.Copy(root, source, dest)
	})
}

func (s *service) Rename(
	ctx context.Context,
	id string,
	oldPath string,
	newPath string,
) error {
	return s.write(ctx, id, "rename", func(root string) error {
		return s.mover.Rename(root, oldPath, newPath)
	})
}

func (s *service) Delete(
	ctx context.Context,
	id string,
	path string,
) error {
	return s.write(ctx, id, "delete", func(root string) error {
		return s.mover.Delete(root, path)
	})
}

func (s *service) Watch(
	ctx context.Context,
	id string,
	key string,
) error {
	place, err := s.place(ctx, id)
	if err != nil {
		return err
	}
	return s.open.Issue(ctx, watching.Watch{Key: key, Root: place.Root, Space: place.Space})
}

func (s *service) Unwatch(
	key string,
) {
	s.open.Close(key)
}

func (s *service) Start(
	ctx context.Context,
	bus port.Bus,
) error {
	return s.open.Start(ctx, bus)
}

func (s *service) place(
	ctx context.Context,
	id string,
) (
	place folderplace.Place,
	err error,
) {
	place, err = s.resolve(ctx, id)
	if err != nil {
		return folderplace.Place{}, fmt.Errorf("file access: place of %s: %w", id, err)
	}
	return place, nil
}

func (s *service) write(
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

func (s *service) checkWritable(
	ctx context.Context,
	place folderplace.Place,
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

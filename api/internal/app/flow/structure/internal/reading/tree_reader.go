package reading

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/listing"
	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/rule"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const spaceLevel = ""

type treeReader struct {
	folders    Folders
	threads    Threads
	extensions Extensions
	owners     rule.Owners
	operations Operations
}

func New(
	folders Folders,
	threads Threads,
	extensions Extensions,
	owners rule.Owners,
	operations Operations,
) Read {
	return &treeReader{folders: folders, threads: threads, extensions: extensions, owners: owners, operations: operations}
}

func (s *treeReader) Tree(
	ctx context.Context,
	space string,
) (
	snapshot listing.Snapshot,
	err error,
) {
	held, err := s.folders.Tree(ctx, space)
	if err != nil {
		return listing.Snapshot{}, fmt.Errorf("structure: tree %s: folders: %w", space, err)
	}
	ids, offset, err := s.threads.Snapshot(ctx, space)
	if err != nil {
		return listing.Snapshot{}, fmt.Errorf("structure: tree %s: threads: %w", space, err)
	}
	roots, err := s.hiddenRoots(ctx, space)
	if err != nil {
		return listing.Snapshot{}, fmt.Errorf("structure: tree %s: %w", space, err)
	}
	hidden := hiddenRows(held.Tree, roots)
	folders, err := s.folderViews(ctx, held.Tree, hidden)
	if err != nil {
		return listing.Snapshot{}, fmt.Errorf("structure: tree %s: %w", space, err)
	}
	return listing.Snapshot{
		Space:   space,
		Rev:     held.Rev,
		Offsets: listing.Offsets{Folders: held.Offset, Threads: offset},
		Folders: folders,
		Threads: threadViews(held.Tree, ids, hidden),
	}, nil
}

func (s *treeReader) hiddenRoots(
	ctx context.Context,
	space string,
) (
	roots []string,
	err error,
) {
	targets, err := s.operations.HiddenTargets(ctx)
	if err != nil {
		return nil, fmt.Errorf("hidden targets: %w", err)
	}
	for _, target := range targets {
		deletesSpace := target.Folder == "" && target.Thread == ""
		if target.Space == space && deletesSpace {
			roots = append(roots, spaceLevel)
		}
		if target.Space == space && target.Folder != "" {
			roots = append(roots, target.Folder)
		}
	}
	return roots, nil
}

func hiddenRows(
	layout tree.Tree,
	roots []string,
) (
	hidden map[string]struct{},
) {
	hidden = map[string]struct{}{}
	for _, root := range roots {
		hideUnder(layout, root, hidden)
	}
	return hidden
}

func hideUnder(
	layout tree.Tree,
	parent string,
	hidden map[string]struct{},
) {
	if parent != spaceLevel {
		hidden[parent] = struct{}{}
	}
	for _, row := range layout.Children(parent) {
		if _, done := hidden[row.ID]; !done {
			hideUnder(layout, row.ID, hidden)
		}
	}
}

func (s *treeReader) folderViews(
	ctx context.Context,
	layout tree.Tree,
	hidden map[string]struct{},
) (
	views []listing.Folder,
	err error,
) {
	known := len(layout.Folders())
	denies, err := s.fileWrites(ctx, layout, hidden)
	if err != nil {
		return nil, err
	}
	for _, stored := range layout.Folders() {
		if _, gone := hidden[stored.ID]; gone {
			continue
		}
		views = append(views, listing.Folder{
			Folder:       stored,
			OwnerEnabled: stored.Owner().IsUser() || s.owners.On(rule.OwnerOf(stored)),
			FileWrite:    denies[nearestOwned(layout, stored, known).ID],
		})
	}
	return views, nil
}

func threadViews(
	layout tree.Tree,
	ids []string,
	hidden map[string]struct{},
) (
	views []listing.Thread,
) {
	for _, id := range ids {
		placement, placed := layout.Placement(thread.ID(id))
		if _, gone := hidden[id]; placed && !gone {
			views = append(views, listing.Thread{ID: id, Placement: placement})
		}
	}
	return views
}

func nearestOwned(
	layout tree.Tree,
	from domainfolder.Folder,
	known int,
) domainfolder.Folder {
	current := from
	for range known + 1 {
		if !current.Owner().IsUser() {
			return current
		}
		parent, found := layout.Folder(current.Parent)
		if !found {
			return domainfolder.Folder{}
		}
		current = parent
	}
	return domainfolder.Folder{}
}

func (s *treeReader) fileWrites(
	ctx context.Context,
	layout tree.Tree,
	hidden map[string]struct{},
) (
	denies map[string]listing.FileWrite,
	err error,
) {
	denies = map[string]listing.FileWrite{}
	owned := map[extension.ID]map[string][]shape.ConstraintRule{}
	for _, stored := range layout.Folders() {
		if _, gone := hidden[stored.ID]; gone || stored.Owner().IsUser() {
			continue
		}
		owner := rule.OwnerOf(stored)
		if _, read := owned[owner]; !read {
			owned[owner], err = s.extensions.ConstraintsByFolder(ctx, owner)
			if err != nil {
				return nil, fmt.Errorf("constraints of %s: %w", owner, err)
			}
		}
		if denied, found := rule.DeniedFileWrite(owned[owner][stored.ID]); found {
			denies[stored.ID] = listing.FileWrite{Denied: true, Reason: denied.Reason}
		}
	}
	return denies, nil
}

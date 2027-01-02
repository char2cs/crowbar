package reading

import (
	"context"
	"fmt"
	"slices"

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

func (s *treeReader) ShownFolder(
	ctx context.Context,
	space string,
	id string,
) (
	shown listing.Folder,
	found bool,
	err error,
) {
	layout, err := s.folders.Above(ctx, space, id)
	if err != nil {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	stored, found := layout.Folder(id)
	if !found {
		return listing.Folder{}, false, nil
	}
	hidden, err := s.hidden(ctx, layout, id)
	if err != nil || hidden {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	deny, err := s.inheritedFileWrite(ctx, layout, id)
	if err != nil {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	return s.viewOf(stored, layout.ParentThread(id), deny), true, nil
}

func (s *treeReader) viewOf(
	stored domainfolder.Folder,
	above thread.ID,
	deny listing.FileWrite,
) listing.Folder {
	return listing.Folder{
		Folder:       stored,
		ParentThread: above,
		OwnerEnabled: stored.Owner().IsUser() || s.owners.On(rule.OwnerOf(stored)),
		FileWrite:    deny,
	}
}

func (s *treeReader) ShownThread(
	ctx context.Context,
	space string,
	id string,
) (
	shown listing.Thread,
	found bool,
	err error,
) {
	layout, err := s.folders.Above(ctx, space, id)
	if err != nil {
		return listing.Thread{}, false, wrapOne(space, id, err)
	}
	placement, found := layout.Placement(thread.ID(id))
	if !found {
		return listing.Thread{}, false, nil
	}
	hidden, err := s.hidden(ctx, layout, id)
	if err != nil || hidden {
		return listing.Thread{}, false, wrapOne(space, id, err)
	}
	return threadView(layout, id, placement), true, nil
}

func wrapOne(
	space string,
	id string,
	err error,
) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("structure: read %s of %s: %w", id, space, err)
}

func (s *treeReader) hidden(
	ctx context.Context,
	layout tree.Tree,
	id string,
) (
	hidden bool,
	err error,
) {
	roots, err := s.hiddenRoots(ctx, layout.Space())
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(roots, func(root string) bool {
		return root == spaceLevel || layout.Within(root, id)
	}), nil
}

func (s *treeReader) inheritedFileWrite(
	ctx context.Context,
	layout tree.Tree,
	id string,
) (
	deny listing.FileWrite,
	err error,
) {
	owned, found := layout.NearestOwned(id)
	if !found {
		return listing.FileWrite{}, nil
	}
	rules, err := s.extensions.ConstraintsByFolder(ctx, rule.OwnerOf(owned))
	if err != nil {
		return listing.FileWrite{}, fmt.Errorf("constraints of folder %s: %w", owned.ID, err)
	}
	if denied, found := rule.DeniedFileWrite(rules[owned.ID]); found {
		return listing.FileWrite{Denied: true, Reason: denied.Reason}, nil
	}
	return listing.FileWrite{}, nil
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
		for _, id := range layout.Covers(root) {
			hidden[id] = struct{}{}
		}
	}
	return hidden
}

func (s *treeReader) folderViews(
	ctx context.Context,
	layout tree.Tree,
	hidden map[string]struct{},
) (
	views []listing.Folder,
	err error,
) {
	denies, err := s.fileWrites(ctx, layout, hidden)
	if err != nil {
		return nil, err
	}
	for _, stored := range layout.Folders() {
		if _, gone := hidden[stored.ID]; gone {
			continue
		}
		owned, _ := layout.NearestOwned(stored.ID)
		views = append(views, s.viewOf(stored, layout.ParentThread(stored.ID), denies[owned.ID]))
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
			views = append(views, threadView(layout, id, placement))
		}
	}
	return views
}

func threadView(
	layout tree.Tree,
	id string,
	placement domainfolder.Placement,
) listing.Thread {
	placement.ParentThread = layout.ParentThread(id)
	return listing.Thread{ID: id, Placement: placement}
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
		rules, readErr := s.constraintsOf(ctx, owned, rule.OwnerOf(stored))
		if readErr != nil {
			return nil, readErr
		}
		if denied, found := rule.DeniedFileWrite(rules[stored.ID]); found {
			denies[stored.ID] = listing.FileWrite{Denied: true, Reason: denied.Reason}
		}
	}
	return denies, nil
}

func (s *treeReader) constraintsOf(
	ctx context.Context,
	read map[extension.ID]map[string][]shape.ConstraintRule,
	owner extension.ID,
) (
	rules map[string][]shape.ConstraintRule,
	err error,
) {
	if held, known := read[owner]; known {
		return held, nil
	}
	rules, err = s.extensions.ConstraintsByFolder(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("constraints of %s: %w", owner, err)
	}
	read[owner] = rules
	return rules, nil
}

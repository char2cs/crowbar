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
	work       Work
}

func New(
	folders Folders,
	threads Threads,
	extensions Extensions,
	owners rule.Owners,
	operations Operations,
	work Work,
) Read {
	return &treeReader{
		folders: folders, threads: threads, extensions: extensions, owners: owners, operations: operations, work: work,
	}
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
	working, err := s.work.WorkingFolders(ctx, space)
	if err != nil {
		return listing.Snapshot{}, fmt.Errorf("structure: tree %s: working rows: %w", space, err)
	}
	folders, err := s.folderViews(ctx, held.Tree, hidden, working)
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
	stored, found, err := s.folders.Folder(ctx, space, id)
	if err != nil || !found {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	hidden, err := s.hidden(ctx, space, id, stored.Parent)
	if err != nil || hidden {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	deny, err := s.inheritedFileWrite(ctx, space, stored)
	if err != nil {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	working, err := s.work.WorkingFolders(ctx, space)
	if err != nil {
		return listing.Folder{}, false, wrapOne(space, id, err)
	}
	return listing.Folder{
		Folder:       stored,
		OwnerEnabled: stored.Owner().IsUser() || s.owners.On(rule.OwnerOf(stored)),
		FileWrite:    deny,
		Working:      slices.Contains(working, id),
	}, true, nil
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
	placement, found, err := s.folders.Placement(ctx, space, thread.ID(id))
	if err != nil || !found {
		return listing.Thread{}, false, wrapOne(space, id, err)
	}
	hidden, err := s.hidden(ctx, space, id, placement.Parent())
	if err != nil || hidden {
		return listing.Thread{}, false, wrapOne(space, id, err)
	}
	return listing.Thread{ID: id, Placement: placement}, true, nil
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
	space string,
	id string,
	parent string,
) (
	hidden bool,
	err error,
) {
	roots, err := s.hiddenRoots(ctx, space)
	if err != nil || len(roots) == 0 {
		return false, err
	}
	if slices.Contains(roots, spaceLevel) {
		return true, nil
	}
	seen := map[string]struct{}{}
	for current := id; current != spaceLevel; {
		if slices.Contains(roots, current) {
			return true, nil
		}
		if _, looped := seen[current]; looped {
			return false, nil
		}
		seen[current] = struct{}{}
		current = parent
		parent, err = s.parentOf(ctx, space, current)
		if err != nil {
			return false, err
		}
	}
	return false, nil
}

func (s *treeReader) parentOf(
	ctx context.Context,
	space string,
	id string,
) (
	parent string,
	err error,
) {
	if id == spaceLevel {
		return spaceLevel, nil
	}
	placement, placed, err := s.folders.Placement(ctx, space, thread.ID(id))
	if err != nil {
		return "", err
	}
	if placed {
		return placement.Parent(), nil
	}
	held, _, err := s.folders.Folder(ctx, space, id)
	return held.Parent, err
}

func (s *treeReader) inheritedFileWrite(
	ctx context.Context,
	space string,
	from domainfolder.Folder,
) (
	deny listing.FileWrite,
	err error,
) {
	current := from
	seen := map[string]struct{}{}
	for current.Owner().IsUser() {
		if _, looped := seen[current.ID]; looped || current.Parent == spaceLevel {
			return listing.FileWrite{}, nil
		}
		seen[current.ID] = struct{}{}
		held, found, readErr := s.folders.Folder(ctx, space, current.Parent)
		if readErr != nil || !found {
			return listing.FileWrite{}, readErr
		}
		current = held
	}
	rules, err := s.extensions.ConstraintsByFolder(ctx, rule.OwnerOf(current))
	if err != nil {
		return listing.FileWrite{}, fmt.Errorf("constraints of folder %s: %w", current.ID, err)
	}
	if denied, found := rule.DeniedFileWrite(rules[current.ID]); found {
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
	working []string,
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
		views = append(views, listing.Folder{
			Folder:       stored,
			OwnerEnabled: stored.Owner().IsUser() || s.owners.On(rule.OwnerOf(stored)),
			FileWrite:    denies[owned.ID],
			Working:      slices.Contains(working, stored.ID),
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

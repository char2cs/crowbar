package structure

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

const (
	spaceLevel    = ""
	ruleFileWrite = "file-write"
	effectDeny    = "deny"
)

func (s *Structure) Tree(
	ctx context.Context,
	space string,
) (
	snapshot ReadSnapshot,
	err error,
) {
	held, err := s.folders.Tree(ctx, space)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("structure: tree %s: folders: %w", space, err)
	}
	records, offset, err := s.threads.Snapshot(ctx, space)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("structure: tree %s: threads: %w", space, err)
	}
	roots, err := s.hiddenRoots(ctx, space)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("structure: tree %s: %w", space, err)
	}
	hidden := hiddenRows(held.Tree, roots)
	folders, err := s.folderViews(ctx, held.Tree, hidden)
	if err != nil {
		return ReadSnapshot{}, fmt.Errorf("structure: tree %s: %w", space, err)
	}
	return ReadSnapshot{
		Space:   space,
		Rev:     held.Rev,
		Offsets: ReadOffsets{Folders: held.Offset, Threads: offset},
		Folders: folders,
		Threads: threadViews(held.Tree, records, hidden),
	}, nil
}

func (s *Structure) hiddenRoots(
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
	tree domainfolder.Tree,
	roots []string,
) (
	hidden map[string]struct{},
) {
	hidden = map[string]struct{}{}
	for _, root := range roots {
		hideUnder(tree, root, hidden)
	}
	return hidden
}

func hideUnder(
	tree domainfolder.Tree,
	parent string,
	hidden map[string]struct{},
) {
	if parent != spaceLevel {
		hidden[parent] = struct{}{}
	}
	for _, row := range tree.Children(parent) {
		if _, done := hidden[row.ID]; !done {
			hideUnder(tree, row.ID, hidden)
		}
	}
}

func (s *Structure) folderViews(
	ctx context.Context,
	tree domainfolder.Tree,
	hidden map[string]struct{},
) (
	views []ReadFolder,
	err error,
) {
	enabled := enabledOwners(s.extensions)
	known := len(tree.Folders())
	denies := map[string]ReadFileWrite{}
	for _, stored := range tree.Folders() {
		if _, gone := hidden[stored.ID]; gone || stored.Owner().IsUser() {
			continue
		}
		denies[stored.ID], err = s.fileWrite(ctx, stored)
		if err != nil {
			return nil, err
		}
	}
	for _, stored := range tree.Folders() {
		if _, gone := hidden[stored.ID]; gone {
			continue
		}
		_, ownerOn := enabled[ownerOf(stored)]
		views = append(views, ReadFolder{
			Folder:       stored,
			OwnerEnabled: stored.Owner().IsUser() || ownerOn,
			FileWrite:    denies[nearestOwned(tree, stored, known).ID],
		})
	}
	return views, nil
}

func threadViews(
	tree domainfolder.Tree,
	records []agent.Thread,
	hidden map[string]struct{},
) (
	views []ReadThread,
) {
	for _, record := range records {
		placement, placed := tree.Placement(domain.ThreadID(record.ID))
		if _, gone := hidden[record.ID]; placed && !gone {
			views = append(views, ReadThread{Thread: record, Placement: placement})
		}
	}
	return views
}

func nearestOwned(
	tree domainfolder.Tree,
	from domainfolder.Folder,
	known int,
) domainfolder.Folder {
	current := from
	for range known + 1 {
		if !current.Owner().IsUser() {
			return current
		}
		parent, found := tree.Folder(current.Parent)
		if !found {
			return domainfolder.Folder{}
		}
		current = parent
	}
	return domainfolder.Folder{}
}

func (s *Structure) fileWrite(
	ctx context.Context,
	owned domainfolder.Folder,
) (
	deny ReadFileWrite,
	err error,
) {
	rules, err := s.extensions.Constraints(ctx, ownerOf(owned), owned.ID)
	if err != nil {
		return ReadFileWrite{}, fmt.Errorf("constraints of folder %s: %w", owned.ID, err)
	}
	for _, rule := range rules {
		if string(rule.On) == ruleFileWrite && string(rule.Effect) == effectDeny {
			return ReadFileWrite{Denied: true, Reason: rule.Reason}, nil
		}
	}
	return ReadFileWrite{}, nil
}

func enabledOwners(
	extensions ReadExtensions,
) (
	enabled map[domain.ExtensionID]struct{},
) {
	enabled = map[domain.ExtensionID]struct{}{}
	for _, provision := range extensions.Catalogue().Interfaces {
		if provision.Available {
			enabled[provision.Provider] = struct{}{}
		}
	}
	return enabled
}

func ownerOf(
	stored domainfolder.Folder,
) domain.ExtensionID {
	return domain.ExtensionID(stored.Owner().String())
}

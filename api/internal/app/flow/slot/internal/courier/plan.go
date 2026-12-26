package courier

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/courier/collection"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot/internal/inquiry"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

func (s *postal) plan(
	ctx context.Context,
	query inquiry.Query,
	mode inquiry.Mode,
) (
	plan []collection.Planned,
	err error,
) {
	owner, ownerKey, err := s.owner(ctx, query)
	if err != nil {
		return nil, err
	}
	contributors, err := s.extensions.Footers(ctx)
	if err != nil {
		return nil, fmt.Errorf("slot: list footer contributors: %w", err)
	}
	call := inquiry.Call{Space: query.Space, Folder: query.Folder, Mode: mode}
	if slices.Contains(contributors, owner) {
		ownerCall := call
		ownerCall.OwnerKey = ownerKey
		plan = append(plan, collection.Planned{Extension: owner, Call: ownerCall})
	}
	for _, id := range contributors {
		if id != owner {
			plan = append(plan, collection.Planned{Extension: id, Call: call})
		}
	}
	return plan, nil
}

func (s *postal) owner(
	ctx context.Context,
	query inquiry.Query,
) (
	owner extension.ID,
	ownerKey string,
	err error,
) {
	if query.Folder == "" {
		return "", "", nil
	}
	snapshot, err := s.folders.Tree(ctx, query.Space)
	if err != nil {
		return "", "", fmt.Errorf("slot: read tree of %s: %w", query.Space, err)
	}
	held, found := snapshot.Tree.Folder(query.Folder)
	if !found {
		return "", "", fmt.Errorf("%w: %s", inquiry.ErrUnknownFolder, query.Folder)
	}
	if held.Owner().IsUser() {
		return "", "", nil
	}
	return extension.ID(held.Owner().String()), held.OwnerKey, nil
}

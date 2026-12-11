package slot

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (s *Slot) plan(
	ctx context.Context,
	query Query,
	mode Mode,
) (
	plan []planned,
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
	call := Call{Space: query.Space, Folder: query.Folder, Mode: mode}
	if slices.Contains(contributors, owner) {
		ownerCall := call
		ownerCall.OwnerKey = ownerKey
		plan = append(plan, planned{extension: owner, call: ownerCall})
	}
	for _, extension := range contributors {
		if extension != owner {
			plan = append(plan, planned{extension: extension, call: call})
		}
	}
	return plan, nil
}

func (s *Slot) owner(
	ctx context.Context,
	query Query,
) (
	owner domain.ExtensionID,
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
		return "", "", fmt.Errorf("%w: %s", ErrUnknownFolder, query.Folder)
	}
	if held.Owner().IsUser() {
		return "", "", nil
	}
	return domain.ExtensionID(held.Owner().String()), held.OwnerKey, nil
}

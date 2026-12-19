package agent

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Tree struct {
	repo *folder.Repository
}

func NewTree(
	repo *folder.Repository,
) *Tree {
	return &Tree{repo: repo}
}

func (t *Tree) Subtree(
	ctx context.Context,
	threadID string,
) (
	members []string,
	err error,
) {
	thread := domainthread.ID(threadID)
	held, err := t.repo.Lookup().OfThread(ctx, thread)
	if errors.Is(err, folder.ErrUnknownThread) {
		return []string{threadID}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("folder repository: subtree of %s: %w", threadID, err)
	}
	for _, member := range held.Tree.ThreadSubtree(thread) {
		members = append(members, member.String())
	}
	return members, nil
}

func (t *Tree) Ancestors(
	ctx context.Context,
	threadID string,
) (
	ancestors []string,
	err error,
) {
	thread := domainthread.ID(threadID)
	held, err := t.repo.Lookup().OfThread(ctx, thread)
	if errors.Is(err, folder.ErrUnknownThread) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("folder repository: ancestors of %s: %w", threadID, err)
	}
	for _, ancestor := range held.Tree.ThreadAncestors(thread) {
		ancestors = append(ancestors, ancestor.String())
	}
	return ancestors, nil
}

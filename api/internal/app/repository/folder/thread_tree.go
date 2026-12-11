package folder

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type ThreadTree struct {
	repo *Repository
}

func NewThreadTree(
	repo *Repository,
) *ThreadTree {
	return &ThreadTree{repo: repo}
}

func (t *ThreadTree) Subtree(
	ctx context.Context,
	threadID string,
) (
	members []string,
	err error,
) {
	thread := domain.ThreadID(threadID)
	held, err := t.repo.lookup().ofThread(ctx, thread)
	if errors.Is(err, ErrUnknownThread) {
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

func (t *ThreadTree) Ancestors(
	ctx context.Context,
	threadID string,
) (
	ancestors []string,
	err error,
) {
	thread := domain.ThreadID(threadID)
	held, err := t.repo.lookup().ofThread(ctx, thread)
	if errors.Is(err, ErrUnknownThread) {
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

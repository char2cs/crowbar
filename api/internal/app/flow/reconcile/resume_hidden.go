package reconcile

import (
	"context"
	"fmt"
)

type ResumeHidden struct {
	operations StoredOperations
}

func NewResumeHidden(
	operations StoredOperations,
) (
	h *ResumeHidden,
) {
	return &ResumeHidden{operations: operations}
}

func (h *ResumeHidden) Targets(
	ctx context.Context,
) (
	targets []ResumeTarget,
	err error,
) {
	unfinished, err := h.operations.Unfinished(ctx)
	if err != nil {
		return nil, fmt.Errorf("reconcile: resume: list unfinished operations: %w", err)
	}
	for _, op := range unfinished {
		if isRemoval(op) {
			targets = append(targets, ResumeTarget{Space: op.Space, Folder: op.Folder})
		}
	}
	return targets, nil
}

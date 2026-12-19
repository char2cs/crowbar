package handoff

import (
	"context"
	"fmt"
	"strings"
)

type Handoff interface {
	AssembleHandoff(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	ThreadContext(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
}

type handoff struct {
	conversations   Conversations
	lineage         Lineage
	lineageTemplate string
}

func NewHandoff(
	conversations Conversations,
	lineage Lineage,
	lineageTemplate string,
) Handoff {
	return &handoff{conversations: conversations, lineage: lineage, lineageTemplate: lineageTemplate}
}

func (h *handoff) AssembleHandoff(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	return h.conversations.AssembleFresh(ctx, threadID)
}

func (h *handoff) ThreadContext(
	ctx context.Context,
	threadID string,
) (
	string,
	error,
) {
	ancestors, err := h.lineage.Ancestors(ctx, threadID)
	if err != nil {
		return "", fmt.Errorf("snapshot: thread context: lineage: %w", err)
	}
	if len(ancestors) == 0 {
		return "", nil
	}
	return strings.ReplaceAll(h.lineageTemplate, "{lineage}", renderLineage(ancestors)), nil
}

func renderLineage(
	ancestors []string,
) string {
	lines := make([]string, 0, len(ancestors))
	for _, id := range ancestors {
		lines = append(lines, "- "+id)
	}
	return strings.Join(lines, "\n")
}

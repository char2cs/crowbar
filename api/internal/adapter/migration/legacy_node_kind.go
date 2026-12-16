package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type legacyNodeKind string

const (
	legacyNodeKindFolder    legacyNodeKind = "folder"
	legacyNodeKindRepo      legacyNodeKind = "repo"
	legacyNodeKindWorkspace legacyNodeKind = "workspace"
	legacyNodeKindChat      legacyNodeKind = "chat"
)

func legacyNodeKindOf(
	raw string,
) (
	kind legacyNodeKind,
	err error,
) {
	switch k := legacyNodeKind(raw); k {
	case legacyNodeKindFolder, legacyNodeKindRepo, legacyNodeKindWorkspace, legacyNodeKindChat:
		return k, nil
	default:
		return "", fmt.Errorf("tree: kind %q: %w", raw, problem.ErrInvalidArgument)
	}
}

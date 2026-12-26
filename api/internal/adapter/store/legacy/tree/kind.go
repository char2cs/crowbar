package tree

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Kind string

const (
	KindFolder    Kind = "folder"
	KindRepo      Kind = "repo"
	KindWorkspace Kind = "workspace"
	KindChat      Kind = "chat"
)

func KindOf(
	raw string,
) (
	kind Kind,
	err error,
) {
	switch k := Kind(raw); k {
	case KindFolder, KindRepo, KindWorkspace, KindChat:
		return k, nil
	default:
		return "", fmt.Errorf("tree: kind %q: %w", raw, problem.ErrInvalidArgument)
	}
}

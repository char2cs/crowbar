package stub

import (
	"context"
)

type Subtree map[string][]string

func (s Subtree) Subtree(
	_ context.Context,
	id string,
) (
	[]string,
	error,
) {
	if members, ok := s[id]; ok {
		return members, nil
	}
	return []string{id}, nil
}

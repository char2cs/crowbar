package legacychat

import (
	"context"
)

type Home struct {
	Ids    []string
	Load   func(ctx context.Context, chatID string) (Chat, error)
	Counts map[string]int64
}

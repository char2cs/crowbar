package migration

import (
	"context"
)

type chatledgerLegacyHome struct {
	ids    []string
	load   func(ctx context.Context, chatID string) (ChatledgerLegacyChat, error)
	counts map[string]int64
}

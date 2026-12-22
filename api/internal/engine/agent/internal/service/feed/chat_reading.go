package feed

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

type chatReading struct {
	records interface {
		Get(ctx context.Context, threadID string) (record.Record, error)
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
	}
	log chatlog.Read
}

func (c chatReading) List(
	ctx context.Context,
	space string,
) (
	summaries []domainthread.Summary,
	err error,
) {
	records, err := c.records.ListBySpace(ctx, space)
	if err != nil {
		return nil, fmt.Errorf("agent: list threads of %s: %w", space, err)
	}
	summaries = make([]domainthread.Summary, 0, len(records))
	for _, found := range records {
		summaries = append(summaries, domainthread.Summary{ID: found.ID, Title: found.Title})
	}
	return summaries, nil
}

func (c chatReading) ReadChatLog(
	ctx context.Context,
	threadID string,
) (
	[]chat.Turn,
	error,
) {
	return c.log.ReadChatLog(ctx, threadID)
}

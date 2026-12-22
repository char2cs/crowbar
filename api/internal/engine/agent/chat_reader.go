package agent

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/graph"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

type ChatReader struct {
	records *store.Store
	log     chatlog.Read
}

func newChatReader(
	stage *graph.Built,
) *ChatReader {
	return &ChatReader{
		records: stage.Records,
		log:     chatlog.NewRead(lookup.NewPresence(stage.Records.Get), stage.Transcript.Turns),
	}
}

func (c *ChatReader) List(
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
	for _, record := range records {
		summaries = append(summaries, domainthread.Summary{ID: record.ID, Title: record.Title})
	}
	return summaries, nil
}

func (c *ChatReader) ReadChatLog(
	ctx context.Context,
	threadID string,
) (
	[]chat.Turn,
	error,
) {
	return c.log.ReadChatLog(ctx, threadID)
}

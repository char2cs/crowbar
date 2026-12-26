package feed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
)

type ChatReader interface {
	List(
		ctx context.Context,
		space string,
	) (
		summaries []domainthread.Summary,
		err error,
	)
	ReadChatLog(
		ctx context.Context,
		threadID string,
	) (
		[]chat.Turn,
		error,
	)
}

func NewChatReader(
	records interface {
		Get(ctx context.Context, threadID string) (record.Record, error)
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
	},
	turns chatlog.ReadTurns,
) ChatReader {
	return chatReading{
		records: records,
		log:     chatlog.NewRead(lookup.NewPresence(records.Get), turns),
	}
}

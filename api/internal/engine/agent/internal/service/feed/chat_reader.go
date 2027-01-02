package feed

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/chat"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lookup"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/chatlog"
	ledgerport "github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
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
	Mentioned(
		ctx context.Context,
		threadID string,
		mentionedID string,
	) (
		bool,
		error,
	)
}

func NewChatReader(
	records interface {
		Get(ctx context.Context, threadID string) (record.Record, error)
		ListBySpace(ctx context.Context, spaceID string) ([]record.Record, error)
	},
	turns chatlog.ReadTurns,
	ledger ledgerport.Reader,
) ChatReader {
	return chatReading{
		records: records,
		log:     chatlog.NewRead(lookup.NewPresence(records.Get), turns),
		ledger:  ledger,
	}
}

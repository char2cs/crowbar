package chatlog

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript/fold"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var ErrChatLogThreadAbsent = errors.New("transcript: chat log: thread not found")

type Read struct {
	Threads port.ThreadPresence
	reads   *fold.ReadTurns
}

func NewRead(
	threads port.ThreadPresence,
	reads *fold.ReadTurns,
) *Read {
	return &Read{Threads: threads, reads: reads}
}

func (c *Read) ReadChatLog(
	ctx context.Context,
	threadID string,
) (
	out []Turn,
	err error,
) {
	present, err := c.Threads.Present(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("transcript: chat log: thread: %w", err)
	}
	if !present {
		return nil, ErrChatLogThreadAbsent
	}
	turns, err := c.reads.Turns(ctx, threadID)
	if err != nil {
		return nil, fmt.Errorf("transcript: chat log: turns: %w", err)
	}
	out = make([]Turn, 0, len(turns))
	for _, t := range turns {
		out = append(out, Turn{Speaker: speaker(t), Body: t.Text})
	}
	return out, nil
}

package transcript

import (
	"context"
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

var ErrChatLogThreadAbsent = errors.New("transcript: chat log: thread not found")

type ChatlogRead struct {
	threads port.ThreadPresence
	reads   *ReadTurns
}

func NewChatlogRead(
	threads port.ThreadPresence,
	reads *ReadTurns,
) *ChatlogRead {
	return &ChatlogRead{threads: threads, reads: reads}
}

func (c *ChatlogRead) ReadChatLog(
	ctx context.Context,
	threadID string,
) (
	out []ChatlogTurn,
	err error,
) {
	present, err := c.threads.Present(ctx, threadID)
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
	out = make([]ChatlogTurn, 0, len(turns))
	for _, t := range turns {
		out = append(out, ChatlogTurn{Speaker: speaker(t), Body: t.Text})
	}
	return out, nil
}

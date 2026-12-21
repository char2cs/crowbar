package chatlog

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type logReader struct {
	threads port.ThreadPresence
	reads   ReadTurns
}

func NewRead(
	threads port.ThreadPresence,
	reads ReadTurns,
) Read {
	return &logReader{threads: threads, reads: reads}
}

func (c *logReader) ReadChatLog(
	ctx context.Context,
	threadID string,
) (
	out []Turn,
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
	out = make([]Turn, 0, len(turns))
	for _, t := range turns {
		out = append(out, Turn{Speaker: speaker(t), Body: t.Text})
	}
	return out, nil
}

package swapfix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runlive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"
)

type FakeSwitchEnder struct {
	Live    table.Table[runlive.RunnerExit]
	Marked  []string
	Quit    []string
	QuitErr error
}

func (e *FakeSwitchEnder) MarkOutgoingEnding(
	threadID string,
) {
	e.Marked = append(e.Marked, threadID)
}

func (e *FakeSwitchEnder) QuitOutgoingCLI(
	_ context.Context,
	threadID string,
) error {
	e.Quit = append(e.Quit, threadID)
	if e.QuitErr == nil && e.Live.Admission != nil {
		e.Live.Remove("r1")
	}
	return e.QuitErr
}

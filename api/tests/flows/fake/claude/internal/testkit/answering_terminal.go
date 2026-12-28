package testkit

import (
	"bytes"
	"io"
	"log/slog"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/terminal"
)

type AnsweringTerminal struct {
	Out  io.Writer
	Keys io.Writer
}

func (t AnsweringTerminal) Write(
	data []byte,
) (
	int,
	error,
) {
	if bytes.Contains(data, []byte(terminal.StatusQuery)) {
		go t.answer()
	}
	return t.Out.Write(data)
}

func (t AnsweringTerminal) answer() {
	if _, err := io.WriteString(t.Keys, terminal.StatusReport); err != nil {
		slog.Debug("testkit: nobody reads the keyboard any more", "err", err)
	}
}

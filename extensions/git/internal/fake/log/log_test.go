package log_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	fakelog "github.com/char2cs/crowbar/extensions/git/internal/fake/log"
)

func TestLogWriteKeepsEntriesInOrder(t *testing.T) {
	log := fakelog.NewLog()
	log.Write(fakelog.LevelInfo, "fetched")
	log.Write(fakelog.LevelError, "boom")
	expect.Equal(t, log.Entries(), []fakelog.LogEntry{
		{Level: fakelog.LevelInfo, Message: "fetched"},
		{Level: fakelog.LevelError, Message: "boom"},
	})
}

func TestLogStatusReplacesThePreviousLines(t *testing.T) {
	log := fakelog.NewLog()
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}, {Tone: "warning", Text: "glab missing"}})
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}})
	expect.Equal(t, log.CurrentStatus(), []fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}})
}

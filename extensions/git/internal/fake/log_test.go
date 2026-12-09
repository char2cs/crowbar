package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestLogWriteKeepsEntriesInOrder(t *testing.T) {
	log := fake.NewLog()
	log.Write(fake.LevelInfo, "fetched")
	log.Write(fake.LevelError, "boom")
	requireEqual(t, log.Entries(), []fake.LogEntry{
		{Level: fake.LevelInfo, Message: "fetched"},
		{Level: fake.LevelError, Message: "boom"},
	})
}

func TestLogStatusReplacesThePreviousLines(t *testing.T) {
	log := fake.NewLog()
	log.Status([]fake.StatusLine{{Tone: "positive", Text: "gh ready"}, {Tone: "warning", Text: "glab missing"}})
	log.Status([]fake.StatusLine{{Tone: "positive", Text: "gh ready"}})
	requireEqual(t, log.CurrentStatus(), []fake.StatusLine{{Tone: "positive", Text: "gh ready"}})
}

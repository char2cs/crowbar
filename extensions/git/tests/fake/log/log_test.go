package log_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"

	fakelog "github.com/char2cs/crowbar/extensions/git/tests/fake/log"
)

func TestLogWriteKeepsEntriesInOrder(t *testing.T) {
	log := fakelog.NewLog()
	log.Write(fakelog.LevelInfo, "fetched")
	log.Write(fakelog.LevelError, "boom")
	expect.Equal(t, log.Entries(), []fakelog.Entry{
		{Level: fakelog.LevelInfo, Message: "fetched"},
		{Level: fakelog.LevelError, Message: "boom"},
	})
}

func TestLogStatusReplacesThePreviousLines(t *testing.T) {
	log := fakelog.NewLog()
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}, {Tone: "warning", Text: "glab missing"}})
	log.Status([]fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}})
	want := []fakelog.StatusLine{{Tone: "positive", Text: "gh ready"}}
	if !reflect.DeepEqual(log.CurrentStatus(), want) {
		t.Fatalf("status = %v", log.CurrentStatus())
	}
}

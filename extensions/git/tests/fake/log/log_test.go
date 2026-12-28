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

func TestLogFactsReplaceThePreviousFacts(t *testing.T) {
	log := fakelog.NewLog()
	log.Facts("Programs", []fakelog.Fact{{Label: "gh", Value: "ready"}, {Label: "glab", Value: "missing"}})
	log.Facts("Tools", []fakelog.Fact{{Label: "gh", Value: "ready"}})
	want := []fakelog.Fact{{Label: "gh", Value: "ready"}}
	expect.Equal(t, log.FactsTitle(), "Tools")
	if !reflect.DeepEqual(log.CurrentFacts(), want) {
		t.Fatalf("facts = %v", log.CurrentFacts())
	}
}

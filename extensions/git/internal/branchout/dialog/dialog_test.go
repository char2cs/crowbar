package dialog_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout/dialog"
)

func TestReplyEncodesTheAnswer(t *testing.T) {
	got, err := dialog.Reply(dialog.Verdict{Problem: "taken"})
	if err != nil || got.Value != `{"problem":"taken"}` {
		t.Fatalf("Reply = %+v, %v", got, err)
	}
}

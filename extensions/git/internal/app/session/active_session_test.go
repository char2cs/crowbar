package session_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func TestNewSessionAnswersTheLastCallEntered(t *testing.T) {
	calls := session.New()
	calls.Enter(invocation.Call{SpaceID: "first"})
	calls.Enter(invocation.Call{SpaceID: "second"})
	if got := calls.Current().SpaceID; got != "second" {
		t.Fatalf("current space = %q, want %q", got, "second")
	}
}

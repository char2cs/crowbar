package session_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type enterCase struct {
	name string
	run  func(calls *session.Session, call guest.Call) error
}

func (tc enterCase) check(t *testing.T) {
	calls := &session.Session{}
	call := guest.Call{SpaceID: "s9", ThreadID: "t9"}
	if err := tc.run(calls, call); err != nil {
		t.Fatalf("run: %v", err)
	}
	got := calls.Current()
	if got.SpaceID != call.SpaceID || got.ThreadID != call.ThreadID {
		t.Fatalf("current = %+v, want %+v", got, call)
	}
}

func enterAction(
	calls *session.Session,
	call guest.Call,
) error {
	idle := func(
		guest.Call,
		string,
	) (
		guest.ActionResult,
		error,
	) {
		return guest.ActionResult{}, nil
	}
	routes := session.Entering(calls, map[string]guest.ActionFunc{"a": idle}, session.EnteringAction)
	_, err := routes["a"](call, "")
	return err
}

func enterTool(
	calls *session.Session,
	call guest.Call,
) error {
	idle := func(
		guest.Call,
		string,
	) (
		guest.ToolOutcome,
		error,
	) {
		return guest.ToolOutcome{}, nil
	}
	_, err := session.EnteringTool(idle, calls.Enter)(call, "")
	return err
}

func enterEvent(
	calls *session.Session,
	call guest.Call,
) error {
	idle := func(
		guest.Call,
		guest.Event,
	) error {
		return nil
	}
	return session.EnteringEvent(idle, calls.Enter)(call, guest.Event{})
}

func enterSlot(
	calls *session.Session,
	call guest.Call,
) error {
	idle := func(guest.Call) (
		[]guest.SlotItem,
		error,
	) {
		return nil, nil
	}
	_, err := session.EnteringSlot(idle, calls.Enter)(call)
	return err
}

func TestSessionRemembersTheCallOfTheRouteThatRan(t *testing.T) {
	cases := []enterCase{
		{"action", enterAction},
		{"tool", enterTool},
		{"event", enterEvent},
		{"slot", enterSlot},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

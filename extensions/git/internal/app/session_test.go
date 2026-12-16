package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type enterCase struct {
	name string
	run  func(calls *app.Session, call guest.Call) error
}

func (tc enterCase) check(t *testing.T) {
	calls := &app.Session{}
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
	calls *app.Session,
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
	routes := app.EnterThrough(calls, map[string]guest.ActionFunc{"a": idle})
	_, err := routes["a"](call, "")
	return err
}

func enterTool(
	calls *app.Session,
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
	_, err := app.EnteringTool(idle, calls)(call, "")
	return err
}

func enterEvent(
	calls *app.Session,
	call guest.Call,
) error {
	idle := func(
		guest.Call,
		guest.Event,
	) error {
		return nil
	}
	return app.EnteringEvent(idle, calls)(call, guest.Event{})
}

func enterSlot(
	calls *app.Session,
	call guest.Call,
) error {
	idle := func(guest.Call) (
		[]guest.SlotItem,
		error,
	) {
		return nil, nil
	}
	_, err := app.EnteringSlot(idle, calls)(call)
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

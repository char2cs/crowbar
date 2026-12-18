package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

type enterCase struct {
	name string
	run  func(calls *app.Session, call invocation.Call) error
}

func (tc enterCase) check(t *testing.T) {
	calls := &app.Session{}
	call := invocation.Call{SpaceID: "s9", ThreadID: "t9"}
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
	call invocation.Call,
) error {
	idle := func(
		invocation.Call,
		string,
	) (
		answer.ActionResult,
		error,
	) {
		return answer.ActionResult{}, nil
	}
	routes := app.EnterThrough(calls, map[string]route.ActionFunc{"a": idle})
	_, err := routes["a"](call, "")
	return err
}

func enterTool(
	calls *app.Session,
	call invocation.Call,
) error {
	idle := func(
		invocation.Call,
		string,
	) (
		answer.ToolOutcome,
		error,
	) {
		return answer.ToolOutcome{}, nil
	}
	_, err := app.EnteringTool(idle, calls)(call, "")
	return err
}

func enterEvent(
	calls *app.Session,
	call invocation.Call,
) error {
	idle := func(
		invocation.Call,
		invocation.Event,
	) error {
		return nil
	}
	return app.EnteringEvent(idle, calls)(call, invocation.Event{})
}

func enterSlot(
	calls *app.Session,
	call invocation.Call,
) error {
	idle := func(invocation.Call) (
		[]slot.Item,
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

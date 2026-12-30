package session_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/route"
	domainslot "github.com/char2cs/crowbar/extensions/guest/slot"
)

type enterCase struct {
	name string
	run  func(calls session.Session, call invocation.Call) error
}

func (tc enterCase) check(t *testing.T) {
	calls := session.New()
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
	calls session.Session,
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
	routes := session.Entering(calls, map[string]route.ActionFunc{"a": idle}, session.EnteringAction)
	_, err := routes["a"](call, "")
	return err
}

func enterTool(
	calls session.Session,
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
	_, err := session.EnteringTool(idle, calls.Enter)(call, "")
	return err
}

func enterEvent(
	calls session.Session,
	call invocation.Call,
) error {
	idle := func(
		invocation.Call,
		invocation.Event,
	) error {
		return nil
	}
	return session.EnteringEvent(idle, calls.Enter)(call, invocation.Event{})
}

func enterSlot(
	calls session.Session,
	call invocation.Call,
) error {
	idle := func(invocation.Call) (
		[]domainslot.Item,
		error,
	) {
		return nil, nil
	}
	_, err := session.EnteringSlot(idle, calls.Enter)(call)
	return err
}

func enterServe(
	calls session.Session,
	call invocation.Call,
) error {
	idle := func(
		invocation.Call,
		string,
	) (
		string,
		error,
	) {
		return "", nil
	}
	_, err := session.EnteringServe(idle, calls.Enter)(call, "")
	return err
}

func TestSessionRemembersTheCallOfTheRouteThatRan(t *testing.T) {
	cases := []enterCase{
		{"action", enterAction},
		{"tool", enterTool},
		{"event", enterEvent},
		{"slot", enterSlot},
		{"serve", enterServe},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.check)
	}
}

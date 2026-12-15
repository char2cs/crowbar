package app_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/app"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestSessionRemembersTheCallOfTheRouteThatRan(t *testing.T) {
	handler := func(
		guest.Call,
		string,
	) (guest.ActionResult, error) {
		return guest.ActionResult{}, nil
	}
	cases := []struct {
		name string
		run  func(calls *app.Session, call guest.Call) error
	}{
		{"action", func(calls *app.Session, call guest.Call) error {
			routes := app.EnterThrough(calls, map[string]guest.ActionFunc{"a": handler})
			_, err := routes["a"](call, "")
			return err
		}},
		{"tool", func(calls *app.Session, call guest.Call) error {
			wrapped := app.EnteringTool(func(guest.Call, string) (guest.ToolOutcome, error) {
				return guest.ToolOutcome{}, nil
			}, calls.Enter)
			_, err := wrapped(call, "")
			return err
		}},
		{"event", func(calls *app.Session, call guest.Call) error {
			wrapped := app.EnteringEvent(func(guest.Call, guest.Event) error { return nil }, calls.Enter)
			return wrapped(call, guest.Event{})
		}},
		{"slot", func(calls *app.Session, call guest.Call) error {
			wrapped := app.EnteringSlot(func(guest.Call) ([]guest.SlotItem, error) { return nil, nil }, calls.Enter)
			_, err := wrapped(call)
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := &app.Session{}
			call := guest.Call{SpaceID: "s9", ThreadID: "t9"}
			if err := tc.run(calls, call); err != nil {
				t.Fatalf("run: %v", err)
			}
			if got := calls.Current(); got.SpaceID != call.SpaceID || got.ThreadID != call.ThreadID {
				t.Fatalf("current = %+v, want %+v", got, call)
			}
		})
	}
}

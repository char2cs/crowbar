package export_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"

	"go.bytecodealliance.org/cm"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

var errHandoff = errors.New("handoff failed")

func migrateFails() error {
	return errHandoff
}

func recordEvent(seen *invocation.Event) route.EventFunc {
	return func(
		_ invocation.Call,
		event invocation.Event,
	) error {
		*seen = event
		return nil
	}
}

func failEvent(err error) route.EventFunc {
	return func(
		invocation.Call,
		invocation.Event,
	) error {
		return err
	}
}

func joinCallerAndArgs(
	call invocation.Call,
	args string,
) (
	string,
	error,
) {
	return call.Caller + args, nil
}

func describeEventResult(result *cm.Result[witguest.Error, struct{}, witguest.Error]) string {
	if result.IsOK() {
		return "ok"
	}
	return describeError(result.Err())
}

func migrateOutcome(result *cm.Result[string, struct{}, string]) string {
	if result.IsOK() {
		return "ok"
	}
	return *result.Err()
}

func TestActivateAndDeactivateSucceed(t *testing.T) {
	bound(guest.Routes{})
	activated := witguest.Exports.Activate(types.Context{})
	requireEqual(t, activated.IsOK(), true)
	witguest.Exports.Deactivate()
}

func TestMigrate(t *testing.T) {
	bound(guest.Routes{Migrations: map[uint32]route.MigrateFunc{1: migrateFails}})
	cases := []struct {
		name string
		from uint32
		want string
	}{
		{"nothing to migrate", 0, "ok"},
		{"failing migration", 1, "handoff failed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := witguest.Exports.Migrate(tc.from)
			requireEqual(t, migrateOutcome(&result), tc.want)
		})
	}
}

func TestOnEventDeliversTheEvent(t *testing.T) {
	var seen invocation.Event
	bound(guest.Routes{Events: map[string]route.EventFunc{"fs.changed": recordEvent(&seen)}})
	result := witguest.Exports.OnEvent("event-1", "fs.changed", `{"p":1}`, types.Context{})
	requireEqual(t, result.IsOK(), true)
	requireEqual(t, seen, invocation.Event{ID: "event-1", Name: "fs.changed", Payload: `{"p":1}`})
}

func TestOnEventOutcomes(t *testing.T) {
	cases := []struct {
		name    string
		event   string
		failure error
		want    string
	}{
		{"success", "fs.changed", nil, "ok"},
		{"needs approval is acked", "fs.changed", problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}, "ok"},
		{"failure is reported", "fs.changed", problem.Failed("exit 1"), "failed:exit 1"},
		{"unknown event", "nothing", nil, "invalid:unknown event: nothing"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bound(guest.Routes{Events: map[string]route.EventFunc{"fs.changed": failEvent(tc.failure)}})
			result := witguest.Exports.OnEvent("event-1", tc.event, "{}", types.Context{})
			requireEqual(t, describeEventResult(&result), tc.want)
		})
	}
}

func TestServe(t *testing.T) {
	bound(guest.Routes{Serves: map[slot.ServeKey]route.ServeFunc{{Interface: "forge", Function: "pr"}: joinCallerAndArgs}})
	served := witguest.Exports.Serve("forge", "pr", "7", types.Context{Caller: cm.Some("ext-")})
	requireEqual(t, *served.OK(), witguest.JSON("ext-7"))
	missing := witguest.Exports.Serve("forge", "nothing", "7", types.Context{})
	requireEqual(t, describeError(missing.Err()), "invalid:unknown serve: forge.nothing")
}

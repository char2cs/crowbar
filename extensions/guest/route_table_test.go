package guest_test

import (
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/guest"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/form"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

var errMigrate = errors.New("handoff failed")

func echoAction(id string) route.ActionFunc {
	return func(
		invocation.Call,
		string,
	) (
		answer.ActionResult,
		error,
	) {
		return answer.ActionResult{Value: id}, nil
	}
}

func echoTool(name string) route.ToolFunc {
	return func(
		invocation.Call,
		string,
	) (
		answer.ToolOutcome,
		error,
	) {
		return answer.ToolOutcome{WaitID: name}, nil
	}
}

func failingEvent(err error) route.EventFunc {
	return func(
		invocation.Call,
		invocation.Event,
	) error {
		return err
	}
}

func describeAction(
	call invocation.Call,
	values string,
) (
	answer.ActionResult,
	error,
) {
	return answer.ActionResult{Value: call.SpaceID + "/" + call.FolderKey + "/" + values}, nil
}

func serveCaller(
	call invocation.Call,
	args string,
) (
	string,
	error,
) {
	return call.Caller + args, nil
}

func footerSlot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	if call.Params["mode"] == "denied" {
		return nil, problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}
	}
	return []slot.Item{{Footer: form.Footer{Submit: "Create"}}}, nil
}

func failMigration() error {
	return errMigrate
}

func registeredRoutes() guest.Routes {
	return guest.Routes{
		Actions: map[string]route.ActionFunc{"git.status": echoAction("git.status"), "git.commit": echoAction("git.commit")},
		Tools:   map[string]route.ToolFunc{"post_comment": echoTool("post_comment"), "get_scope": echoTool("get_scope")},
		Events: map[string]route.EventFunc{
			"fs.changed": failingEvent(errors.New("routed fs.changed")),
			"timer:poll": failingEvent(errors.New("routed timer:poll")),
		},
	}
}

func dispatched(
	router guest.Router,
	kind string,
	id string,
) string {
	switch kind {
	case "action":
		result, err := router.Action(id, invocation.Call{}, "{}")
		return fmt.Sprint(result.Value, "|", err)
	case "tool":
		outcome, err := router.Tool(id, invocation.Call{}, "{}")
		return fmt.Sprint(outcome.WaitID, "|", err)
	default:
		return fmt.Sprint(router.Event(invocation.Call{}, invocation.Event{Name: id}))
	}
}

func TestRouterRoutesEveryRegisteredID(t *testing.T) {
	router := guest.NewRouter(registeredRoutes())
	cases := []struct {
		kind string
		id   string
		want string
	}{
		{"action", "git.status", "git.status|<nil>"},
		{"action", "git.commit", "git.commit|<nil>"},
		{"tool", "post_comment", "post_comment|<nil>"},
		{"tool", "get_scope", "get_scope|<nil>"},
		{"event", "fs.changed", "routed fs.changed"},
		{"event", "timer:poll", "routed timer:poll"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			requireEqual(t, dispatched(router, tc.kind, tc.id), tc.want)
		})
	}
}

func unroutedError(
	router guest.Router,
	kind string,
) error {
	switch kind {
	case "action":
		_, err := router.Action("git.missing", invocation.Call{}, "{}")
		return err
	case "tool":
		_, err := router.Tool("missing", invocation.Call{}, "{}")
		return err
	case "serve":
		_, err := router.Serve(slot.ServeKey{Interface: "forge", Function: "missing"}, invocation.Call{}, "{}")
		return err
	}
	return nil
}

func TestRouterRejectsUnroutedIDs(t *testing.T) {
	router := guest.NewRouter(guest.Routes{})
	cases := []struct {
		kind string
		want problem.Error
	}{
		{"action", problem.Invalid("unknown action: git.missing")},
		{"tool", problem.Invalid("unknown tool: missing")},
		{"serve", problem.Invalid("unknown serve: forge.missing")},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			requireEqual(t, problem.AsError(unroutedError(router, tc.kind)), tc.want)
		})
	}
}

func TestAnEventNobodyAskedForIsHandledWithoutAWord(t *testing.T) {
	router := guest.NewRouter(guest.Routes{})
	err := router.Event(invocation.Call{}, invocation.Event{Name: "crowbar.started"})
	requireEqual(t, err, nil)
}

func TestRouterPassesCallAndPayload(t *testing.T) {
	router := guest.NewRouter(guest.Routes{
		Actions: map[string]route.ActionFunc{"git.status": describeAction},
		Serves:  map[slot.ServeKey]route.ServeFunc{{Interface: "forge", Function: "pr"}: serveCaller},
	})
	call := invocation.Call{SpaceID: "space-1", FolderKey: "repo:/a"}
	result, err := router.Action("git.status", call, `{"a":1}`)
	requireEqual(t, err, nil)
	requireEqual(t, result.Value, `space-1/repo:/a/{"a":1}`)
	served, err := router.Serve(slot.ServeKey{Interface: "forge", Function: "pr"}, invocation.Call{Caller: "ext-"}, "7")
	requireEqual(t, err, nil)
	requireEqual(t, served, "ext-7")
}

func TestRouterEventAcksNeedsApproval(t *testing.T) {
	plain := errors.New("boom")
	refused := problem.Refused("loop cap")
	failed := problem.Failed("exit 1")
	cases := []struct {
		Name    string
		failure error
		want    error
	}{
		{"success", nil, nil},
		{"needs approval", problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}, nil},
		{"wrapped needs approval", fmt.Errorf("status: %w", problem.Error{Kind: problem.KindNeedsApproval, Message: "process:git"}), nil},
		{"refused", refused, refused},
		{"failed", failed, failed},
		{"plain", plain, plain},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			router := guest.NewRouter(guest.Routes{Events: map[string]route.EventFunc{"fs.changed": failingEvent(tc.failure)}})
			requireEqual(t, router.Event(invocation.Call{}, invocation.Event{Name: "fs.changed"}), tc.want)
		})
	}
}

func TestRouterSlot(t *testing.T) {
	router := guest.NewRouter(guest.Routes{Slots: map[string]route.SlotFunc{"new-thread.footer": footerSlot}})
	calls := []invocation.Call{
		{Params: map[string]string{"mode": "import"}},
		{Params: map[string]string{"mode": "denied"}},
	}
	footer := []slot.Item{{Footer: form.Footer{Submit: "Create"}}}
	cases := []struct {
		Name    string
		surface string
		want    [][]slot.Item
	}{
		{"routed surface", "new-thread.footer", [][]slot.Item{footer, nil}},
		{"unknown surface", "other", [][]slot.Item{nil, nil}},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEqual(t, router.Slot(tc.surface, calls), tc.want)
		})
	}
}

func TestRouterMigrate(t *testing.T) {
	router := guest.NewRouter(guest.Routes{Migrations: map[uint32]route.MigrateFunc{1: failMigration}})
	cases := []struct {
		Name string
		from uint32
		want error
	}{
		{"registered version", 1, errMigrate},
		{"nothing to migrate", 0, nil},
		{"unknown version", 7, nil},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			requireEqual(t, router.Migrate(tc.from), tc.want)
		})
	}
}

func requireEqual[T any](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

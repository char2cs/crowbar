package guest_test

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/form"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
)

const (
	manifestPath    = "../../crowbar.extension.yaml"
	wasmManifest    = "/ext/crowbar.extension.yaml"
	actionPattern   = `(?m)^\s+- \{ id: (git\.[A-Za-z0-9.-]+),`
	handlersBlock   = `(?s)handlers:\s*\[(.*?)\]`
	handlerPattern  = `git\.[A-Za-z0-9.-]+`
	schedulePattern = `(?m)^\s+- \{ id: ([a-z-]+),\s+every:`
	toolPattern     = `(?m)^\s+- name: ([a-z_]+)$`
	eventsPattern   = `subscribe:\s*\[(.*?)\]`
	minimumActions  = 30
	toolCount       = 8
	eventCount      = 12
)

var errMigrate = errors.New("handoff failed")

func manifestText(t *testing.T) string {
	t.Helper()
	path := manifestPath
	if runtime.GOOS == "wasip1" {
		path = wasmManifest
	}
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	return string(text)
}

func firstGroups(
	pattern string,
	text string,
) (groups []string) {
	for _, match := range regexp.MustCompile(pattern).FindAllStringSubmatch(text, -1) {
		groups = append(groups, match[1])
	}
	return groups
}

func manifestActions(text string) []string {
	listed := regexp.MustCompile(handlerPattern).FindAllString(strings.Join(firstGroups(handlersBlock, text), " "), -1)
	return append(firstGroups(actionPattern, text), listed...)
}

func manifestEvents(text string) (names []string) {
	for _, list := range firstGroups(eventsPattern, text) {
		for name := range strings.SplitSeq(list, ",") {
			names = append(names, strings.TrimSpace(name))
		}
	}
	for _, id := range firstGroups(schedulePattern, text) {
		names = append(names, "timer:"+id)
	}
	return append(names, "extension.activated", "permission.granted")
}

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
		return nil, problem.NeedsApproval("process:git")
	}
	return []slot.Item{{Footer: form.Footer{Submit: "Create"}}}, nil
}

func failMigration() error {
	return errMigrate
}

func manifestRoutes(text string) (routes guest.Routes) {
	routes = guest.Routes{
		Actions: map[string]route.ActionFunc{},
		Tools:   map[string]route.ToolFunc{},
		Events:  map[string]route.EventFunc{},
	}
	for _, id := range manifestActions(text) {
		routes.Actions[id] = echoAction(id)
	}
	for _, name := range firstGroups(toolPattern, text) {
		routes.Tools[name] = echoTool(name)
	}
	for _, name := range manifestEvents(text) {
		routes.Events[name] = failingEvent(errors.New("routed " + name))
	}
	return routes
}

func dispatchedActions(
	router *guest.Router,
	ids []string,
) (values []string) {
	for _, id := range ids {
		result, err := router.Action(id, invocation.Call{}, "{}")
		values = append(values, fmt.Sprint(result.Value, "|", err))
	}
	return values
}

func dispatchedTools(
	router *guest.Router,
	names []string,
) (values []string) {
	for _, name := range names {
		outcome, err := router.Tool(name, invocation.Call{}, "{}")
		values = append(values, fmt.Sprint(outcome.WaitID, "|", err))
	}
	return values
}

func dispatchedEvents(
	router *guest.Router,
	names []string,
) (values []string) {
	for _, name := range names {
		values = append(values, fmt.Sprint(router.Event(invocation.Call{}, invocation.Event{Name: name})))
	}
	return values
}

func expected(
	names []string,
	suffix func(string) string,
) (values []string) {
	for _, name := range names {
		values = append(values, suffix(name))
	}
	return values
}

func routed(name string) string {
	return name + "|<nil>"
}

func routedEvent(name string) string {
	return "routed " + name
}

func TestRouterRoutesEveryManifestID(t *testing.T) {
	text := manifestText(t)
	actions := manifestActions(text)
	tools := firstGroups(toolPattern, text)
	events := manifestEvents(text)
	rootfix.RequireEqual(t, len(actions) >= minimumActions, true)
	rootfix.RequireEqual(t, len(tools), toolCount)
	rootfix.RequireEqual(t, len(events), eventCount)
	router := guest.NewRouter(manifestRoutes(text))
	rootfix.RequireEqual(t, dispatchedActions(router, actions), expected(actions, routed))
	rootfix.RequireEqual(t, dispatchedTools(router, tools), expected(tools, routed))
	rootfix.RequireEqual(t, dispatchedEvents(router, events), expected(events, routedEvent))
}

func unroutedError(
	router *guest.Router,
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
	default:
		return router.Event(invocation.Call{}, invocation.Event{Name: "missing"})
	}
}

func TestRouterRejectsUnroutedIDs(t *testing.T) {
	router := guest.NewRouter(guest.Routes{})
	cases := []struct {
		kind string
		want problem.Error
	}{
		{"action", problem.Invalid("unknown action: git.missing")},
		{"tool", problem.Invalid("unknown tool: missing")},
		{"event", problem.Invalid("unknown event: missing")},
		{"serve", problem.Invalid("unknown serve: forge.missing")},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			rootfix.RequireEqual(t, problem.AsError(unroutedError(router, tc.kind)), tc.want)
		})
	}
}

func TestRouterPassesCallAndPayload(t *testing.T) {
	router := guest.NewRouter(guest.Routes{
		Actions: map[string]route.ActionFunc{"git.status": describeAction},
		Serves:  map[slot.ServeKey]route.ServeFunc{{Interface: "forge", Function: "pr"}: serveCaller},
	})
	call := invocation.Call{SpaceID: "space-1", FolderKey: "repo:/a"}
	result, err := router.Action("git.status", call, `{"a":1}`)
	rootfix.RequireEqual(t, err, nil)
	rootfix.RequireEqual(t, result.Value, `space-1/repo:/a/{"a":1}`)
	served, err := router.Serve(slot.ServeKey{Interface: "forge", Function: "pr"}, invocation.Call{Caller: "ext-"}, "7")
	rootfix.RequireEqual(t, err, nil)
	rootfix.RequireEqual(t, served, "ext-7")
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
		{"needs approval", problem.NeedsApproval("process:git"), nil},
		{"wrapped needs approval", fmt.Errorf("status: %w", problem.NeedsApproval("process:git")), nil},
		{"refused", refused, refused},
		{"failed", failed, failed},
		{"plain", plain, plain},
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			router := guest.NewRouter(guest.Routes{Events: map[string]route.EventFunc{"fs.changed": failingEvent(tc.failure)}})
			rootfix.RequireEqual(t, router.Event(invocation.Call{}, invocation.Event{Name: "fs.changed"}), tc.want)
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
			rootfix.RequireEqual(t, router.Slot(tc.surface, calls), tc.want)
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
			rootfix.RequireEqual(t, router.Migrate(tc.from), tc.want)
		})
	}
}

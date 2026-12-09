package export_test

import (
	"strings"
	"testing"

	witguest "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func actionReturning(result guest.ActionResult) guest.ActionFunc {
	return func(
		guest.Call,
		string,
	) (
		guest.ActionResult,
		error,
	) {
		return result, nil
	}
}

func toolReturning(
	outcome guest.ToolOutcome,
	err error,
) guest.ToolFunc {
	return func(
		guest.Call,
		string,
	) (
		guest.ToolOutcome,
		error,
	) {
		return outcome, err
	}
}

func describeFollowUp(followUp *types.FollowUp) string {
	if tab := followUp.OpenIdeTab(); tab != nil {
		return "ide-tab:" + tab.F0 + ":" + joinPairs(tab.F1.Slice())
	}
	if open := followUp.OpenNewThread(); open != nil {
		return "new-thread:" + string(open.Parent) + ":" + open.Mode
	}
	if attach := followUp.Attach(); attach != nil {
		return "attach:" + attach[0] + ":" + attach[1]
	}
	for kind, target := range map[string]*string{
		"thread": followUp.OpenThread(),
		"enter":  followUp.EnterFolder(),
		"reveal": followUp.RevealFolder(),
		"panel":  followUp.ShowPanel(),
	} {
		if target != nil {
			return kind + ":" + *target
		}
	}
	return "none"
}

func joinPairs(pairs [][2]string) string {
	joined := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		joined = append(joined, pair[0]+"="+pair[1])
	}
	return strings.Join(joined, ",")
}

func TestActionFollowUps(t *testing.T) {
	cases := []struct {
		name string
		then guest.FollowUp
		want string
	}{
		{"ide tab", guest.FollowUp{Kind: guest.FollowOpenIDETab, Target: "review", Params: map[string]string{"b": "2", "a": "1"}}, "ide-tab:review:a=1,b=2"},
		{"thread", guest.FollowUp{Kind: guest.FollowOpenThread, Target: "t"}, "thread:t"},
		{"enter folder", guest.FollowUp{Kind: guest.FollowEnterFolder, Target: "f"}, "enter:f"},
		{"reveal folder", guest.FollowUp{Kind: guest.FollowRevealFolder, Target: "f"}, "reveal:f"},
		{"panel", guest.FollowUp{Kind: guest.FollowShowPanel, Target: "changes"}, "panel:changes"},
		{"new thread", guest.FollowUp{Kind: guest.FollowOpenNewThread, Target: "repo:/a", Value: "import"}, "new-thread:repo:/a:import"},
		{"attach", guest.FollowUp{Kind: guest.FollowAttach, Target: "drawing", Value: "id-1"}, "attach:drawing:id-1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bound(guest.Routes{Actions: map[string]guest.ActionFunc{"git.x": actionReturning(guest.ActionResult{Value: "v", Then: &tc.then})}})
			result := witguest.Exports.Action("git.x", types.Context{}, "{}")
			requireEqual(t, result.OK().Value, types.JSON("v"))
			requireEqual(t, describeFollowUp(result.OK().Then.Some()), tc.want)
		})
	}
}

func TestActionWithoutFollowUp(t *testing.T) {
	bound(guest.Routes{Actions: map[string]guest.ActionFunc{"git.x": actionReturning(guest.ActionResult{Value: "v"})}})
	result := witguest.Exports.Action("git.x", types.Context{}, "{}")
	requireEqual(t, result.OK().Then.None(), true)
}

func mcpOutcome(name string) types.ToolOutcome {
	result := witguest.Exports.McpCall(name, "{}", types.Context{})
	return *result.OK()
}

func TestMcpCallOutcomes(t *testing.T) {
	bound(guest.Routes{Tools: map[string]guest.ToolFunc{
		"done": toolReturning(guest.ToolOutcome{Result: guest.ToolResult{
			Text:    "done",
			Images:  []guest.Image{{Name: "a.png", Data: []byte{1, 2}}},
			IsError: true,
		}}, nil),
		"wait":   toolReturning(guest.ToolOutcome{WaitID: "wait-1"}, nil),
		"denied": toolReturning(guest.ToolOutcome{}, guest.NeedsApproval("process:git")),
	}})
	outcome := mcpOutcome("done")
	done := outcome.Done()
	requireEqual(t, done.Text, "done")
	requireEqual(t, done.IsError, true)
	requireEqual(t, done.Images.Slice()[0].F0, "a.png")
	requireEqual(t, done.Images.Slice()[0].F1.Slice(), []uint8{1, 2})
	waiting := mcpOutcome("wait")
	requireEqual(t, *waiting.Pending(), "wait-1")
	denied := witguest.Exports.McpCall("denied", "{}", types.Context{})
	requireEqual(t, describeError(denied.Err()), "needs-approval:process:git")
}

func TestMcpCallWithoutImages(t *testing.T) {
	bound(guest.Routes{Tools: map[string]guest.ToolFunc{"plain": toolReturning(guest.ToolOutcome{Result: guest.ToolResult{Text: "ok"}}, nil)}})
	outcome := mcpOutcome("plain")
	done := outcome.Done()
	requireEqual(t, done.Images.Len(), uintptr(0))
}

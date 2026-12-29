package composer_test

import (
	"strings"
	"testing"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed/internal/composer"
)

func TestAtRest_ReadsTheMarkerBelowTheInputLineOnly(t *testing.T) {
	const marker = "  auto mode on · esc to interrupt"
	cases := []struct {
		name string
		text string
		want bool
	}{
		{"working", "answer\n❯\u00a0\n----\n" + marker, true},
		{"idle", "answer\n❯\u00a0\n----\n  auto mode on", false},
		{"someone wrote about it", marker + "\n❯\u00a0\n----\n  auto mode on", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			screen := terminal.ScreenState{Text: tc.text, CursorRow: 1, CursorCol: 2}

			assert.Equal(t, tc.want, !composer.AtRest(claude(t), screen))
			assert.True(t, composer.AtRest(&mapping.AliasDescriptor{}, screen))
		})
	}
}

func TestRegression_ARedrawOfAScreenAtWorkNeverReadsAsAtRestWhereverItIsCut(t *testing.T) {
	d := claude(t)
	atRest := func(
		t *testing.T,
		shown terminal.ScreenState,
		drawn string,
	) {
		t.Helper()
		require.False(t, composer.AtRest(d, shown), "cut after byte %d: %q", len(drawn), drawn[max(0, len(drawn)-20):])
	}
	for name, tc := range redraws(t) {
		t.Run(name, func(t *testing.T) { tc.eachCut(t, atRest) })
	}
}

func TestAtRest_NeedsACompleteInputLineAndItsFooter(t *testing.T) {
	silent := claude(t)
	silent.Presentation.PromptSubmit.Type.Composer.AtWork = nil
	blank := terminal.ScreenState{}
	cases := []struct {
		name   string
		d      *mapping.AliasDescriptor
		screen terminal.ScreenState
		rest   bool
	}{
		{"idle", claude(t), recording(t, "idle-fresh-80x24"), true},
		{"a turn that shows only its activity", claude(t), recording(t, "midturn-80x24"), false},
		{"idle with a suggestion", claude(t), recording(t, "idle-ghost-120x40"), true},
		{"a draft", claude(t), recording(t, "draft-80x24"), true},
		{"a draft with the cursor at its start", claude(t), recording(t, "draft-home-120x40"), true},
		{"a draft on two lines", claude(t), recording(t, "paste-multiline-80x24"), true},
		{"a dialog", claude(t), recording(t, "help-dialog-80x24"), false},
		{"nothing drawn", claude(t), blank, false},
		{"no footer yet", claude(t), terminal.ScreenState{Text: "answer\n❯\u00a0\n\n", CursorRow: 1, CursorCol: 2}, false},
		{"the cursor still in the footer", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mo", CursorRow: 2, CursorCol: 9}, false},
		{"the footer wrapped by a narrow terminal", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mode on · esc to int\nerrupt", CursorCol: 2}, false},
		{"a picture not finished", claude(t), terminal.ScreenState{Text: "❯\u00a0\n----\n  auto mode on", CursorCol: 2, Unfinished: true}, false},
		{"a CLI that never says it works", silent, blank, true},
		{"a CLI with no input line", &mapping.AliasDescriptor{}, blank, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.rest, composer.AtRest(tc.d, tc.screen))
		})
	}
}

func complete(
	t *testing.T,
	width int,
	said []string,
	footer string,
) terminal.ScreenState {
	t.Helper()
	rule := strings.Repeat("─", width)
	rows := append([]string{"❯ look around", ""}, said...)
	input := len(rows) + 2
	rows = append(rows, "", rule, "❯\u00a0", rule, "  Est. usage: $0.07", footer)
	for _, row := range rows {
		require.LessOrEqual(t, uniseg.StringWidth(row), width, row)
	}
	return terminal.ScreenState{Text: strings.Join(rows, "\n"), CursorRow: input, CursorCol: 2, BracketedPaste: true}
}

func TestRegression_ACutFooterDoesNotMakeABusyCLILookIdle(t *testing.T) {
	answered := []string{"● Looking around"}
	billowing := []string{"● Looking around", "", "✳ Billowing… (8s · ↓ 124 tokens)"}
	started := []string{"✳ Billowing…"}
	done := []string{"● Looking around", "", "✻ Cogitated for 17s · done 10:30 PM"}
	cases := []struct {
		name   string
		width  int
		footer string
		said   []string
		rest   bool
	}{
		{"45, first second", 45, "  ⏵⏵ auto mode on (shift+tab to cycle) · ←…", started, false},
		{"45, the hint whole", 45, "  ⏵⏵ auto mode on · esc to interrupt · ← 1…", answered, false},
		{"45, the hint cut", 45, "  ⏵⏵ auto mode on · PR #318 · esc to inter…", answered, false},
		{"45, the hint cut to two letters", 45, "  ⏵⏵ auto mode on · PR #318 · 1 shell · es…", answered, false},
		{"45, the hint cut and an activity", 45, "  ⏵⏵ auto mode on · PR #318 · 1 shell · es…", billowing, false},
		{"60, first second", 60, "  ⏵⏵ auto mode on (shift+tab to cycle) · esc to interrupt…", started, false},
		{"60", 60, "  ⏵⏵ auto mode on · PR #318 · esc to interrupt · ← 1 agent", answered, false},
		{"80", 80, "  ⏵⏵ auto mode on (shift+tab to cycle) · PR #318 · esc to interrupt · ← 1 age…", answered, false},
		{"80, a shell", 80, "  ⏵⏵ auto mode on · PR #318 · 1 shell · esc to interrupt · ← 1 agent · ↓ to m…", answered, false},
		{"120", 120, "  ⏵⏵ auto mode on (shift+tab to cycle) · PR #318 · esc to interrupt · ← 1 agent", answered, false},
		{"200", 200, "  ⏵⏵ auto mode on (shift+tab to cycle) · PR #318 · esc to interrupt · ← 1 agent", billowing, false},
		{"60 at rest", 60, "  ⏵⏵ auto mode on (shift+tab to cycle) · PR #318 · ← 1 ag…", done, true},
		{"60 at rest, no closing row", 60, "  ⏵⏵ auto mode on (shift+tab to cycle) · PR #318 · ← 1 ag…", answered, true},
		{"45 at rest, a shell", 45, "  ⏵⏵ auto mode on · PR #318 · 1 shell · ← …", done, true},
		{"45 at rest, nothing left behind the separator", 45, "  ⏵⏵ auto mode on · PR #318 · 1 shell · …", answered, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.rest, composer.AtRest(claude(t), complete(t, tc.width, tc.said, tc.footer)))
		})
	}
}

func TestRegression_OnlyTheRowNextToTheInputBoxTellsAnActivity(t *testing.T) {
	const cut = "  ⏵⏵ auto mode on · PR #318 · 1 shell · ← …"
	cases := []struct {
		name string
		said []string
		rest bool
	}{
		{"no brackets yet", []string{"✳ Billowing…"}, false},
		{"a dot", []string{"· Bunning… (7s · ↓ 82 tokens)"}, false},
		{"a star", []string{"✶ Manifesting… (8s · ↓ 82 tokens)"}, false},
		{"the brackets cut", []string{"✶ Manifesting the tests… (1m 8s · ↓ 82 …"}, false},
		{"a tip under it", []string{"✳ Billowing… (8s)", "  ⎿  Tip: ask for a plan"}, false},
		{"a task list under it", []string{"✳ Billowing… (8s)", "  ⎿  ◼ Read", "     ◻ Write", ""}, false},
		{"a closed turn", []string{"✻ Cogitated for 17s · done 10:30 PM"}, true},
		{"a closed turn, cut", []string{"✻ Cogitated for 1h 17m 20s · done 10:30 P…"}, true},
		{"an answer that trails off", []string{"● Let me think…"}, true},
		{"a second line of an answer", []string{"● A list", "  · Bunning… (7s)"}, true},
		{"the user's words", []string{"❯ and then…"}, true},
		{"an activity above an answer", []string{"✳ Billowing… (8s)", "", "● Done"}, true},
		{"an activity above a closed turn", []string{"✳ Billowing…", "✻ Cogitated for 17s · done 10:30 PM"}, true},
		{"nothing said", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.rest, composer.AtRest(claude(t), complete(t, 45, tc.said, cut)))
		})
	}
}

func TestAtRest_FollowsTheSignsTheDescriptorDeclares(t *testing.T) {
	hinted := complete(t, 45, nil, "  ⏵⏵ auto mode on · esc to inter…")
	unseparated := complete(t, 45, nil, "  esc to inter…")
	active := complete(t, 45, []string{"✳ Billowing…"}, "  ⏵⏵ auto mode on")
	cases := []struct {
		name    string
		declare func(signs *mapping.AliasDescriptorAtWorkSpec)
		screen  terminal.ScreenState
		rest    bool
	}{
		{"no hint, a cut hint shows", func(signs *mapping.AliasDescriptorAtWorkSpec) { signs.Hint, signs.Separator = "", "" }, hinted, true},
		{"no hint, an activity shows", func(signs *mapping.AliasDescriptorAtWorkSpec) { signs.Hint, signs.Separator = "", "" }, active, false},
		{"no activity, an activity shows", func(signs *mapping.AliasDescriptorAtWorkSpec) { signs.Activity = nil }, active, true},
		{"no activity, a cut hint shows", func(signs *mapping.AliasDescriptorAtWorkSpec) { signs.Activity = nil }, hinted, false},
		{"no separator, the hint is cut", func(signs *mapping.AliasDescriptorAtWorkSpec) { signs.Separator = "" }, unseparated, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := claude(t)
			tc.declare(d.Presentation.PromptSubmit.Type.Composer.AtWork)

			require.Equal(t, tc.rest, composer.AtRest(d, tc.screen))
		})
	}
}

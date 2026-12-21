package termscreen_test

import (
	"context"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const codexUsageLimitScreen = `
■ You've hit your usage limit. Upgrade to Pro (https://chatgpt.com/explore/pro), visit
https://chatgpt.com/codex/settings/usage to purchase more credits or try again at Aug 22nd, 2026
12:30 PM.

› Implement {feature}
  ⏎ send   ⌃J newline   ⌃T transcript   ⌃C quit
`

const codexUsageLimitSentence = "■ You've hit your usage limit. Upgrade to Pro " +
	"(https://chatgpt.com/explore/pro), visit https://chatgpt.com/codex/settings/usage " +
	"to purchase more credits or try again at Aug 22nd, 2026 12:30 PM."

const usageLimitNotice = "terminal_notices:\n" +
	"  - { kind: usage_limit, anchor: '■', needle: \"You've hit your usage limit\", ends_turn: true }\n"

func TestMatchTerminalNotice_Text(t *testing.T) {
	filler := strings.Repeat("\nfiller row that never goes blank", 40)
	tests := []struct {
		name   string
		screen string
		want   string
	}{
		{name: "the providers own sentence with its wrapped continuation", screen: codexUsageLimitScreen, want: codexUsageLimitSentence},
		{name: "bounded capture", screen: "■ You've hit your usage limit." + filler, want: "■ You've hit your usage limit." + strings.Repeat(" filler row that never goes blank", 7)},
		{name: "runs to the bottom of the screen", screen: "■ You've hit your usage limit.\nTry again later.", want: "■ You've hit your usage limit. Try again later."},
		{name: "narrow pane", screen: "■ You've hit your\nusage limit. Upgrade to\nPro, visit later.", want: "■ You've hit your usage limit. Upgrade to Pro, visit later."},
		{name: "banner at the first column after a quote", screen: "› codex said this, why?\n\n■ You've hit your usage limit. Upgrade to Pro", want: "■ You've hit your usage limit. Upgrade to Pro"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, matched := termscreen.MatchTerminalNotice(probe(t, usageLimitNotice), tc.screen)

			require.True(t, matched)
			assert.Equal(t, "usage_limit", got.Kind)
			assert.Equal(t, "You've hit your usage limit", got.Needle)
			assert.True(t, got.EndsTurn)
			assert.Equal(t, tc.want, got.Text)
		})
	}
}

func TestMatchTerminalNotice_NoMatch(t *testing.T) {
	tests := []struct {
		name   string
		notice string
		screen string
	}{
		{name: "quoted in prose", notice: usageLimitNotice, screen: "• The docs say You've hit your usage limit when credits run out."},
		{name: "quoted in the composer", notice: usageLimitNotice, screen: "› why does codex print You've hit your usage limit?\n  ⏎ send"},
		{name: "unanchored banner", notice: usageLimitNotice, screen: "You've hit your usage limit."},
		{name: "indented banner", notice: usageLimitNotice, screen: "› codex said this, why?\n  ■ You've hit your usage limit. Upgrade to Pro\n  ⏎ send"},
		{name: "ordinary screen", notice: usageLimitNotice, screen: "› Explain this codebase\n  ⏎ send   ⌃J newline"},
		{name: "empty screen", notice: usageLimitNotice, screen: ""},
		{name: "provider declaring nothing", notice: "", screen: codexUsageLimitScreen},
		{name: "notice without an anchor", notice: "terminal_notices:\n  - { kind: usage_limit, needle: \"You've hit your usage limit\" }\n", screen: codexUsageLimitScreen},
		{name: "punctuation-only needle", notice: "terminal_notices:\n  - { kind: usage_limit, anchor: '■', needle: '··· ⏎' }\n", screen: codexUsageLimitScreen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, matched := termscreen.MatchTerminalNotice(probe(t, tc.notice), tc.screen)

			assert.False(t, matched)
		})
	}
}

func TestMatchTerminalNotice_NilDescriptorIsSafe(t *testing.T) {
	_, matched := termscreen.MatchTerminalNotice(nil, codexUsageLimitScreen)

	assert.False(t, matched)
}

func TestMatchTerminalNotice_EndsTurnIsCarriedNotAssumed(t *testing.T) {
	notice := "terminal_notices:\n  - { kind: usage_limit, anchor: '■', needle: \"You've hit your usage limit\" }\n"

	got, matched := termscreen.MatchTerminalNotice(probe(t, notice), codexUsageLimitScreen)

	require.True(t, matched)
	assert.False(t, got.EndsTurn)
}

func TestMatchTerminalNotice_FirstDeclaredMatchWins(t *testing.T) {
	notices := "terminal_notices:\n" +
		"  - { kind: usage_limit, anchor: '■', needle: \"You've hit your usage limit\", ends_turn: true }\n" +
		"  - { kind: usage_limit, anchor: '■', needle: \"You've hit\" }\n"

	got, matched := termscreen.MatchTerminalNotice(probe(t, notices), codexUsageLimitScreen)

	require.True(t, matched)
	assert.Equal(t, "You've hit your usage limit", got.Needle)
}

func TestMatchTerminalNotice_ShippedCodex(t *testing.T) {
	tests := []struct {
		id   string
		want bool
	}{
		{id: "codex", want: true},
		{id: "claude"},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			_, matched := termscreen.MatchTerminalNotice(shipped(t, tc.id), codexUsageLimitScreen)

			assert.Equal(t, tc.want, matched)
		})
	}
}

func shipped(
	t *testing.T,
	id string,
) *descriptor.Descriptor {
	t.Helper()
	d, err := descriptor.New("").Get(context.Background(), id, nil)
	require.NoError(t, err)
	return d
}

package termscreen_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn/internal/termscreen"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const claudeTrustScreen = `
╭───────────────────────────────────────────────╮
│ Do you trust the files in this folder?         │
│                                               │
│ /Users/somebody/code/project                  │
│                                               │
│ ❯ 1. Yes, I trust this folder                  │
│   2. No, exit                                  │
│                                               │
│ Enter to confirm · Esc to cancel               │
╰───────────────────────────────────────────────╯
`

const declaringPrompts = "terminal_prompts:\n" +
	"  - { kind: workspace_trust, needle: 'I trust this folder' }\n" +
	"  - { needle: 'Enter to confirm' }\n"

const reversedPrompts = "terminal_prompts:\n" +
	"  - { needle: 'Enter to confirm' }\n" +
	"  - { kind: workspace_trust, needle: 'I trust this folder' }\n"

func TestMatchTerminalPrompt(t *testing.T) {
	tests := []struct {
		name       string
		prompts    string
		screen     string
		wantKind   string
		wantNeedle string
		wantMatch  bool
	}{
		{name: "trust dialog from its real screen", prompts: declaringPrompts, screen: claudeTrustScreen, wantKind: "workspace_trust", wantNeedle: "I trust this folder", wantMatch: true},
		{name: "specific wins regardless of order", prompts: reversedPrompts, screen: claudeTrustScreen, wantKind: "workspace_trust", wantNeedle: "I trust this folder", wantMatch: true},
		{name: "unidentified prompt reports no kind", prompts: declaringPrompts, screen: "  Sign in\n  Enter to confirm · Esc to cancel", wantNeedle: "Enter to confirm", wantMatch: true},
		{name: "survives wrapping and padding", prompts: declaringPrompts, screen: "│   ❯ 1. Yes, I trust\n│   this folder      │", wantKind: "workspace_trust", wantNeedle: "I trust this folder", wantMatch: true},
		{name: "ordinary screen", prompts: declaringPrompts, screen: "> Ready. Try \"fix the failing test\"\n  shift+tab to cycle"},
		{name: "punctuation-only screen", prompts: declaringPrompts, screen: "╭──────╮\n│      │\n╰──────╯"},
		{name: "empty screen", prompts: declaringPrompts, screen: ""},
		{name: "punctuation-only needle is ignored", prompts: "terminal_prompts:\n  - { needle: '· ⏎' }\n", screen: "an ordinary screen"},
		{name: "provider declaring nothing", prompts: "", screen: claudeTrustScreen},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, matched := termscreen.MatchTerminalPrompt(probe(t, tc.prompts), tc.screen)

			assert.Equal(t, tc.wantMatch, matched)
			assert.Equal(t, tc.wantKind, got.Kind)
			assert.Equal(t, tc.wantNeedle, got.Needle)
		})
	}
}

func TestMatchTerminalPrompt_NilDescriptorIsSafe(t *testing.T) {
	_, matched := termscreen.MatchTerminalPrompt(nil, claudeTrustScreen)

	assert.False(t, matched)
}

func TestMatchTerminalPrompt_CarriesTheDeclaredAnswers(t *testing.T) {
	prompts := "terminal_prompts:\n  - needle: 'I trust this folder'\n    answers:\n      - { id: accept, label: Trust workspace, keys: \"\\r\" }\n"

	got, matched := termscreen.MatchTerminalPrompt(probe(t, prompts), claudeTrustScreen)

	require.True(t, matched)
	require.Len(t, got.Answers, 1)
	assert.Equal(t, "accept", got.Answers[0].ID)
	assert.Equal(t, "Trust workspace", got.Answers[0].Label)
	assert.Equal(t, "\r", got.Answers[0].Keys)
}

func TestMatchTerminalPrompt_ShippedDescriptors(t *testing.T) {
	trustScreen, err := os.ReadFile("testdata/claude-trust-2.1.319.screen")
	require.NoError(t, err)
	tests := []struct {
		name      string
		id        string
		screen    string
		wantMatch bool
		wantKind  string
		wantKeys  []string
	}{
		{name: "claude onboarding", id: "claude", screen: "Welcome to Claude Code v2.1.281\n Let's get started.\n Choose the text style that looks best with your terminal\n ❯ 2. Dark mode ✔", wantMatch: true},
		{name: "claude login", id: "claude", screen: "Claude Code can be used with your Claude subscription\n Select login method:\n ❯ Claude account with subscription", wantMatch: true},
		{name: "claude command dialog", id: "claude", screen: "  Help   General   Commands   Custom commands\n", wantMatch: true},
		{name: "claude aims trust answer", id: "claude", screen: string(trustScreen), wantMatch: true, wantKind: "workspace_trust", wantKeys: []string{"\x1b[B\r"}},
		{name: "codex generic block", id: "codex", screen: "› 1. Yes, continue\n  2. No, exit\n  Press enter to continue", wantMatch: true},
		{name: "claude ordinary", id: "claude", screen: "> Ready.\n  shift+tab to cycle · ? for shortcuts"},
		{name: "codex ordinary", id: "codex", screen: "> Ready.\n  shift+tab to cycle · ? for shortcuts"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, matched := termscreen.MatchTerminalPrompt(shipped(t, tc.id), tc.screen)

			assert.Equal(t, tc.wantMatch, matched)
			assert.Equal(t, tc.wantKind, got.Kind)
			assert.Equal(t, tc.wantKeys, answerKeys(got))
		})
	}
}

func TestTerminalPromptDeclared(t *testing.T) {
	tests := []struct {
		name string
		d    *descriptor.Descriptor
		want bool
	}{
		{name: "declaring", d: probe(t, declaringPrompts), want: true},
		{name: "silent", d: probe(t, "")},
		{name: "nil", d: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, termscreen.TerminalPromptDeclared(tc.d))
		})
	}
}

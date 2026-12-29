package prompt_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/prompt/expression"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
)

func withType(d *spec.Descriptor) *spec.Descriptor {
	d = withPromptSubmit(d)
	d.Presentation.PromptSubmit.Type = &prompt.TypeSpec{
		Input:         prompt.InputPaste,
		Submit:        "\r",
		AcceptsDuring: []string{prompt.DuringTurn, prompt.DuringCompaction},
		SkipPrefixes:  []string{"!"},
		Literal:       []prompt.LiteralSpec{{Match: &expression.Match{}, Before: " ", After: "\n"}},
		Composer:      prompt.ComposerSpec{RowPrefix: "❯ "},
	}
	return d
}

func TestPromptSubmit_AcceptsADeclaredType(t *testing.T) {
	require.NoError(t, rule.Apply(withType(valid())))
}

func pattern(
	t *testing.T,
	source string,
) *expression.Match {
	t.Helper()
	var match expression.Match
	require.NoError(t, yaml.Unmarshal([]byte(strconv.Quote(source)), &match))
	return &match
}

func TestPromptSubmit_AcceptsEachSignOfACLIAtWork(t *testing.T) {
	for name, signs := range map[string]*prompt.AtWorkSpec{
		"a hint":                    {Hint: "esc to stop"},
		"a hint and its separator":  {Hint: "esc to stop", Separator: "·"},
		"an activity":               {Activity: pattern(t, "^x")},
		"a hint beside an activity": {Hint: "esc to stop", Separator: "·", Activity: pattern(t, "^x")},
	} {
		t.Run(name, func(t *testing.T) {
			d := withType(valid())
			d.Presentation.PromptSubmit.Type.Composer.AtWork = signs
			require.NoError(t, rule.Apply(d))
		})
	}
}

func TestPromptSubmit_AcceptsATypeWithNoSkipPrefixes(t *testing.T) {
	d := withType(valid())
	d.Presentation.PromptSubmit.Type.SkipPrefixes = nil
	require.NoError(t, rule.Apply(d))
}

func TestPromptSubmit_AWhitespaceOnlyRowPrefixIsStillAPrefix(t *testing.T) {
	d := withType(valid())
	d.Presentation.PromptSubmit.Type.Composer.RowPrefix = " "
	require.NoError(t, rule.Apply(d))
}

func TestPromptSubmit_RejectsTheBrokenTypeShapes(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{"unknown input", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Input = "raw" }, "type.input"},
		{"no input", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Input = "" }, "type.input"},
		{"typed keys", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Input = "keys" }, "type.input"},
		{"an unknown moment", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.AcceptsDuring = []string{"sleep"} }, "type.accepts_during"},
		{"no submit key", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Submit = "" }, "type.submit"},
		{"no composer row prefix", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Composer.RowPrefix = "" }, "type.composer.row_prefix"},
		{"an unknown ghost", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Composer.Ghost = "grey" }, "type.composer.ghost"},
		{"at work without a sign", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.Composer.AtWork = &prompt.AtWorkSpec{} }, "at_work needs a hint or an activity"},
		{"at work with a blank hint", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Composer.AtWork = &prompt.AtWorkSpec{Hint: " "}
		}, "at_work.hint is blank"},
		{"a separator inside the hint", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Composer.AtWork = &prompt.AtWorkSpec{Hint: "stop · esc", Separator: "·"}
		}, "at_work.separator"},
		{"a separator without a hint", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Composer.AtWork = &prompt.AtWorkSpec{Separator: "·", Activity: pattern(t, "^x")}
		}, "at_work.separator"},
		{"an activity found anywhere in a row", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Composer.AtWork = &prompt.AtWorkSpec{Activity: pattern(t, "x…$")}
		}, "at_work.activity must start with ^"},
		{"an empty skip prefix", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.SkipPrefixes = []string{""} }, "type.skip_prefixes"},
		{"an empty skip suffix", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Type.SkipSuffixes = []string{""} }, "type.skip_suffixes"},
		{"a literal rule that matches nothing", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Literal = []prompt.LiteralSpec{{After: " "}}
		}, "type.literal.match"},
		{"a literal rule that presses a key", func(d *spec.Descriptor) {
			d.Presentation.PromptSubmit.Type.Literal = []prompt.LiteralSpec{{Match: &expression.Match{}, After: "\r"}}
		}, "type.literal may only add"},
		{"no restart fallback", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Strategy = "" }, "unsupported strategy"},
		{"no resume fallback", func(d *spec.Descriptor) { d.Session.Resume = nil }, "requires session.resume"},
		{"no fresh fallback", func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Fresh = nil }, "fresh is empty"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withType(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestPromptSubmit_AcceptsTheOneStrategyThisDaemonImplements(t *testing.T) {
	require.NoError(t, rule.Apply(withPromptSubmit(valid())))
}

func TestPromptSubmit_AcceptsADeclaredLeadingSigil(t *testing.T) {
	d := withPromptSubmit(valid())
	d.Presentation.PromptSubmit.LeadingSigils = &prompt.LeadingSigilsSpec{Chars: []string{"!"}, Escape: " "}
	require.NoError(t, rule.Apply(d))
}

func TestPromptSubmit_RejectsTheBrokenShapes(t *testing.T) {
	testCases := []struct {
		name    string
		mutate  func(*spec.Descriptor)
		wantMsg string
	}{
		{
			"unknown strategy",
			func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Strategy = "telepathy" },
			"unsupported strategy",
		},
		{
			"no resume argument",
			func(d *spec.Descriptor) { d.Session.Resume = nil },
			"requires session.resume",
		},
		{
			"empty fresh steps",
			func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Fresh = nil },
			"fresh is empty",
		},
		{
			"empty resume steps",
			func(d *spec.Descriptor) { d.Presentation.PromptSubmit.Resume = nil },
			"resume is empty",
		},
		{
			"a verb other than pass_arg",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.Fresh = []inject.Step{
					{Verb: "write_file", Args: map[string]any{"path": "/tmp/x", "content": "{message}"}},
				}
			},
			"may only pass argv",
		},
		{
			"message placed twice",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.Fresh = []inject.Step{
					passArg(map[string]any{"positional": "{message}"}),
					passArg(map[string]any{"positional": "{message}"}),
				}
			},
			"exactly once",
		},
		{
			"message never placed",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.Fresh = []inject.Step{
					passArg(map[string]any{"positional": "--"}),
				}
			},
			"exactly once",
		},
		{
			"leading sigils declared with no characters",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.LeadingSigils = &prompt.LeadingSigilsSpec{Escape: " "}
			},
			"leading_sigils.chars is empty",
		},
		{
			"a leading sigil that is the empty string",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.LeadingSigils = &prompt.LeadingSigilsSpec{
					Chars: []string{""}, Escape: " ",
				}
			},
			"holds an empty entry",
		},
		{
			"no escape to hide the sigil behind",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.LeadingSigils = &prompt.LeadingSigilsSpec{Chars: []string{"!"}}
			},
			"leading_sigils.escape is required",
		},
		{
			"an escape that opens with the very sigil it must hide",
			func(d *spec.Descriptor) {
				d.Presentation.PromptSubmit.LeadingSigils = &prompt.LeadingSigilsSpec{
					Chars: []string{"!"}, Escape: "!!",
				}
			},
			"starts with the sigil",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withPromptSubmit(valid())
			tc.mutate(d)
			err := rule.Apply(d)
			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func withPromptSubmit(d *spec.Descriptor) *spec.Descriptor {
	d.Session.Resume = &session.ArgSpec{Arg: "--resume {id}"}
	d.Presentation.PromptSubmit = &prompt.SubmitSpec{
		Strategy: prompt.DeliveryRestartTUI,
		Fresh:    []inject.Step{passArg(map[string]any{"positional": "{message}"})},
		Resume:   []inject.Step{passArg(map[string]any{"positional": "{message}"})},
	}
	return d
}

func passArg(args map[string]any) inject.Step {
	return inject.Step{Verb: "pass_arg", Args: args}
}

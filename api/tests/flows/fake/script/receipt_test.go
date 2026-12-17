package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestReceiptWords(t *testing.T) {
	tests := []struct {
		name      string
		receipt   script.Receipt
		wantWords string
		wantSent  bool
	}{
		{name: "the words as typed", wantWords: "rename", wantSent: true},
		{name: "words overtaken by a draft", receipt: script.Receipt{Prefix: "half"}, wantWords: "halfrename", wantSent: true},
		{name: "no words echoed", receipt: script.Receipt{Blank: true}, wantSent: true},
		{name: "no receipt at all", receipt: script.Receipt{None: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			words, sent := tc.receipt.Words("rename")
			require.Equal(t, tc.wantWords, words)
			require.Equal(t, tc.wantSent, sent)
		})
	}
}

func TestScriptSelectsStepsByPrompt(t *testing.T) {
	parsed, err := script.Parse([]byte(`steps:
  - {do: receipt, on: rename, prefix: half}
  - {do: refuse-launch, on: no CLI}
  - {do: sleep}
`))
	require.NoError(t, err)
	tests := []struct {
		name        string
		prompt      string
		wantReceipt script.Receipt
		wantFound   bool
		wantRefused bool
	}{
		{name: "a prompt that is overtaken", prompt: "rename the helper", wantReceipt: script.Receipt{Prefix: "half"}, wantFound: true},
		{name: "a launch that is refused", prompt: "a prompt no CLI will see", wantRefused: true},
		{name: "any other prompt", prompt: "hello"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			receipt, found := parsed.ReceiptFor(tc.prompt)
			require.Equal(t, tc.wantReceipt, receipt)
			require.Equal(t, tc.wantFound, found)
			require.Equal(t, tc.wantRefused, parsed.Refuses(tc.prompt))
		})
	}
}

func TestStepAppliesToItsPrompt(t *testing.T) {
	tests := []struct {
		name   string
		source string
		prompt string
		want   bool
	}{
		{name: "no condition", source: "{do: sleep}", prompt: "anything", want: true},
		{name: "the prompt holds the text", source: "{do: sleep, on: ten}", prompt: "count to ten", want: true},
		{name: "the prompt lacks the text", source: "{do: sleep, on: ten}", prompt: "say hi"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var step script.Step
			require.NoError(t, yaml.Unmarshal([]byte(tc.source), &step))
			require.Equal(t, tc.want, step.AppliesTo(tc.prompt))
		})
	}
}

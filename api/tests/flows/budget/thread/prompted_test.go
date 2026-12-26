package thread

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func delivered(
	t *testing.T,
	claude string,
	body []byte,
) string {
	t.Helper()
	var held struct {
		Prompt string `json:"prompt"`
		Text   string `json:"text"`
	}
	require.NoError(t, json.Unmarshal(body, &held))
	launch(t, claude, held.Prompt+held.Text)
	return held.Prompt + held.Text
}

func read(
	path string,
	said string,
) string {
	if strings.HasSuffix(path, rowsSuffix) {
		return `{"rows":[{"kind":"assistant_text","body":{"text":"you said: <moved> ` + said + `"}}]}`
	}
	return `{"working":false}`
}

func TestPromptsTimeEveryPromptReachingTheProvider(t *testing.T) {
	provider, claude := providerIn(t)
	said := ""
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Body != nil {
			said = delivered(t, claude, request.Body)
			return `{}`
		}
		return read(request.Path, said)
	}}
	measured, err := sceneOn(open, provider).prompts(context.Background())
	require.NoError(t, err)
	require.Len(t, measured.engine, actions)
	for index, engine := range measured.engine {
		require.Equal(t, measured.total[index], engine+measured.startup[index])
		require.Equal(t, providerStartup, measured.startup[index])
	}
	require.Contains(t, measured.verdict(nil).Detail, "start-up "+providerStartup.String())
}

func cancelling(
	cancel context.CancelFunc,
	rows string,
	held string,
) func(binding.Request) string {
	looks := 0
	return func(
		request binding.Request,
	) string {
		looks++
		if looks > 2 {
			cancel()
		}
		if strings.HasSuffix(request.Path, rowsSuffix) {
			return rows
		}
		return held
	}
}

func TestAnsweredWaitsForTheAssistantAndAnIdleThread(t *testing.T) {
	tests := []struct {
		name string
		rows string
		held string
	}{
		{name: "only the user said it", rows: `{"rows":[{"kind":"user_message","body":{"text":"tok"}}]}`, held: `{}`},
		{name: "the thread still works", rows: `{"rows":[{"kind":"assistant_text","body":{"text":"you said: tok"}}]}`, held: `{"working":true}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			open := &fakeSession{answer: cancelling(cancel, tc.rows, tc.held)}
			provider, _ := providerIn(t)
			require.ErrorIs(t, sceneOn(open, provider).answered(ctx, "t", "tok"), context.Canceled)
		})
	}
}

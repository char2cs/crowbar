package conform_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func dialed(
	delivery string,
	extra string,
) func(string) string {
	return func(doc string) string {
		return asDialed(doc, delivery, extra)
	}
}

func asDialed(
	doc string,
	delivery string,
	extra string,
) string {
	formats := map[string]string{"websocket": "jsonrpc_text", "http": "sse"}
	doc = strings.Replace(doc, "delivery: stdio", "delivery: "+delivery, 1)
	doc = strings.Replace(doc, "format: ndjson", "format: "+formats[delivery], 1)
	return replaceServeLine(doc, extra)
}

func replaceServeLine(
	doc string,
	extra string,
) string {
	lines := strings.Split(doc, "\n")
	for index, line := range lines {
		if strings.HasPrefix(line, "    serve: ") {
			lines[index] = strings.TrimSuffix(extra, "\n")
		}
	}
	return strings.Join(lines, "\n")
}

func TestAPIServeStep_TheAppServerMustAnswerInitialize(t *testing.T) {
	cases := map[string]step.Status{
		"serve_answers": step.StatusPass,
		"serve_hangs":   step.StatusFail,
		"serve_exits":   step.StatusFail,
	}
	for transcript, want := range cases {
		t.Run(transcript, func(t *testing.T) {
			report := Run(t, Scenario{Descriptor: "serve.yaml", Transcript: transcript})

			step := StepNamed(t, report, "api_serve")

			assert.Equal(t, want, step.Status, step.Detail)
		})
	}
}

func TestAPIServeStep_ANonAPIProviderIsSkipped(t *testing.T) {
	report := Run(t, Scenario{Descriptor: "descriptor.yaml", Transcript: "healthy"})

	stepValue := StepNamed(t, report, "api_serve")

	assert.Equal(t, step.StatusSkip, stepValue.Status)
	assert.Equal(t, "not an api-transport provider", stepValue.Detail)
}

func TestAPIServeStep_ADialedProviderIsCheckedThroughItsConnectCommand(t *testing.T) {
	cases := map[string]struct {
		edit   func(string) string
		status step.Status
		detail string
	}{
		"websocket whose connect command fails": {
			dialed("websocket", "    connect: [/bin/sh, -c, 'exit 4']\n    connect_map: { url: url }\n"),
			step.StatusFail, "connect",
		},
		"websocket whose connect command succeeds": {
			dialed("websocket", "    connect: [/bin/sh, -c, 'exit 0']\n    connect_map: { url: url }\n"),
			step.StatusPass, "answered over the endpoint runtime.api.connect names",
		},
		"http opens nothing before its first request": {
			dialed("http", "    connect: [/bin/sh, -c, 'exit 0']\n    connect_map: { url: url }\n    requests:\n      create: { method: POST, path: /runs }\n    stream: { path: /events }\n"),
			step.StatusSkip, "http delivery opens no connection before its first request",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			report := Run(t, Scenario{Descriptor: "serve.yaml", Transcript: "serve_answers", Edit: tc.edit})

			step := StepNamed(t, report, "api_serve")

			assert.Equal(t, tc.status, step.Status, step.Detail)
			assert.Contains(t, step.Detail, tc.detail)
		})
	}
}

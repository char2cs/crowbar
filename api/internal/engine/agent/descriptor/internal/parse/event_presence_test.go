package parse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
)

const capturedFence = `
  interrupt:
    out: turn/cancel
    send: { generation: "{fence}" }
`

const rememberedFence = `
  interrupt:
    out: turn/cancel
    send: { generation: "{captured.fence}" }
`

func TestParse_AnOutboundSendMayReferenceCapturedValues(t *testing.T) {
	capturing := replaceOnce(minimalDescriptor,
		"events:\n",
		"events:\n  prompt:\n    fresh:\n      - call: turn/start\n        send: { text: \"{text}\" }\n        capture: { fence: turn.generation }\n")
	remembering := replaceOnce(minimalDescriptor, "    serve: [acme, serve]\n",
		"    serve: [acme, serve]\n    remember:\n      - { in: turn/started, capture: { fence: turn.generation } }\n")

	tests := []struct {
		name     string
		document string
	}{
		{name: "a step capture", document: capturing + capturedFence},
		{name: "a remembered frame value", document: remembering + rememberedFence},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := mustParse(t, tc.document)

			assert.NotEmpty(t, d.Events["interrupt"].Send["generation"])
		})
	}
}

func TestParse_AnOutboundSendRefusesAnUncapturedValue(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{name: "an uncaptured value", document: minimalDescriptor + capturedFence, want: `"fence"`},
		{name: "an unremembered frame value", document: minimalDescriptor + rememberedFence, want: `"captured.fence"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse.Parse([]byte(tc.document))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

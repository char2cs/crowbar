package parse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
)

func TestParse_ChecksEachEventAgainstItsVocabularyRule(t *testing.T) {
	tests := []struct {
		name     string
		document string
		want     string
	}{
		{
			name:     "an outbound event declared inbound",
			document: replaceOnce(minimalDescriptor, "    out: thread/compact/start", "    in: thread/compact/start"),
			want:     "declared with in: but the vocabulary says it is out",
		},
		{
			name:     "an unaccepted reply",
			document: replaceOnce(minimalDescriptor, `deny: '{"decision":"denied"}'`, `shrug: '{}'`),
			want:     `declares no reply "shrug"`,
		},
		{
			name:     "an event naming nothing",
			document: replaceOnce(minimalDescriptor, "    in: thread/started\n", ""),
			want:     "declares no in:, out:, ask:",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse.Parse([]byte(tc.document))

			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

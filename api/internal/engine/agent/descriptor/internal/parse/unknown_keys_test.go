package parse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/parse"
)

func TestUnknownKeys_IsEmptyWhenNothingIsUnknown(t *testing.T) {
	for name, document := range map[string]string{
		"a clean descriptor": minimalDescriptor,
		"unparseable yaml":   "id: [",
	} {
		t.Run(name, func(t *testing.T) {
			assert.Empty(t, parse.UnknownKeys([]byte(document)))
		})
	}
}

func TestUnknownKeys_NamesAKeyTheFormatDoesNotDefine(t *testing.T) {
	got := parse.UnknownKeys([]byte(minimalDescriptor + "surprise: true\n"))

	require.Len(t, got, 1)
	assert.Contains(t, got[0], "field surprise not found")
}

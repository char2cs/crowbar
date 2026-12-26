package hook

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHook_ZeroValueAnnouncesNothing(
	t *testing.T,
) {
	var out bytes.Buffer

	require.NoError(t, Hook{}.AnnounceReady(t.Context(), &out, "unix:///tmp/x.sock"))

	assert.Empty(t, out.String())
	assert.Empty(t, Hook{}.Options())
}

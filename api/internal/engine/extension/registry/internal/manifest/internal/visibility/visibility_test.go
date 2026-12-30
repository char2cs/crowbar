package visibility_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/visibility"
)

type checkCase struct {
	name   string
	value  visibility.List
	reason string
}

func TestCheck(t *testing.T) {
	tests := []checkCase{
		{name: "one allowed", value: visibility.List{"folder"}},
		{name: "several allowed", value: visibility.List{"folder", "thread"}},
		{name: "none", reason: "is required"},
		{name: "one not allowed", value: visibility.List{"folder", "space"}, reason: "must be one of folder | thread"},
		{name: "one twice", value: visibility.List{"folder", "folder"}, reason: `"folder" is declared twice`},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt checkCase) run(
	t *testing.T,
) {
	err := visibility.Check("x.when", tt.value, "folder", "thread")

	if tt.reason == "" {
		require.NoError(t, err)
		return
	}
	var bad refuse.BadPackage
	require.ErrorAs(t, err, &bad)
	assert.Equal(t, "x.when", bad.Key)
	assert.Equal(t, tt.reason, bad.Reason)
}

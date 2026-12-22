package registry_test

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/registry"
)

func TestNew_ResolvesDescriptorsFromTheGivenFiles(t *testing.T) {
	shipped, found := descriptor.New("").EmbeddedSource("claude")
	require.True(t, found)
	files := fstest.MapFS{"descriptors/claude.yaml": {Data: shipped.Raw}}

	list, err := registry.New("", files, svgicon.NewValidator()).List(context.Background(), nil)

	require.NoError(t, err)
	require.Equal(t, []string{"claude"}, idsOf(list))
}

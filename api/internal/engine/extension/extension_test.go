package extension_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestBundledCarriesAPackageForEachItNames(
	t *testing.T,
) {
	carried, err := extension.Bundled()

	require.NoError(t, err)
	for _, member := range carried {
		assert.NotEmpty(t, member.Package, member.ID)
	}
}

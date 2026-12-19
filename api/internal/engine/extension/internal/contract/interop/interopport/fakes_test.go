package interopport_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/stretchr/testify/require"
)

func MustOrigin(
	t *testing.T,
	kind string,
	name string,
) domain.Origin {
	t.Helper()
	origin, err := domain.NewOrigin(kind, name)
	require.NoError(t, err)
	return origin
}

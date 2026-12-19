package stubserver_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/stubserver"
)

func TestExtensionRoutePrefixesListEveryControlRoute(t *testing.T) {
	require.Equal(t, []string{stubserver.RouteEnable, stubserver.RouteDisable, stubserver.RouteApprove}, stubserver.ExtensionRoutePrefixes())
}

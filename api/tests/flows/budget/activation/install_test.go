package activation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInstallStopsAtTheFirstFailure(t *testing.T) {
	p := &probe{config: brokenConfig(t), root: t.TempDir()}
	compile, err := p.install(context.Background())
	require.ErrorContains(t, err, "install")
	require.Empty(t, compile)
}

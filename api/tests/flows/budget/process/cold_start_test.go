package process

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestColdStartsNeedAnEngine(t *testing.T) {
	p := &probe{config: brokenConfig(t), root: t.TempDir()}
	samples, err := p.coldStarts(context.Background())
	require.ErrorContains(t, err, "cold start")
	require.Empty(t, samples)
}

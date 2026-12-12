package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestBootPassRun(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, extension.NewBootPass(r.ext).Run(t.Context()))
}

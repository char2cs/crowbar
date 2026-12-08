package bundle_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/bundle"
)

func TestUnpackRejected(t *testing.T) {
	err := bundle.UnpackRejected{Key: "ui/index.html", Reason: "sha256 differs from files"}

	require.ErrorIs(t, err, bundle.ErrUnpackRejected)
	require.Contains(t, err.Error(), "ui/index.html: sha256 differs from files")
}

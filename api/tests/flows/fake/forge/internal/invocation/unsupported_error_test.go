package invocation

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUnsupportedError(t *testing.T) {
	err := UnsupportedError{Name: "gh", Args: Arguments{"repo", "view"}}
	require.ErrorIs(t, err, ErrUnsupported)
	require.EqualError(t, err, "gh: unsupported call [repo view] (flows fake)")
}

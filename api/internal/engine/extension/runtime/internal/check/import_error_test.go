package check

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImportError(t *testing.T) {
	err := error(&ImportError{Name: "wasi:http/types@0.2.0"})
	require.ErrorIs(t, err, ErrNotAllowed)
	require.Contains(t, err.Error(), "wasi:http/types@0.2.0")
	require.Equal(t, ErrNotAllowed, errors.Unwrap(err))
}

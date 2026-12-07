package wacogo

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImportError(t *testing.T) {
	err := error(&ImportCheckError{Name: "wasi:http/types@0.2.0"})
	require.ErrorIs(t, err, ErrImportNotAllowed)
	require.Contains(t, err.Error(), "wasi:http/types@0.2.0")
	require.Equal(t, ErrImportNotAllowed, errors.Unwrap(err))
}

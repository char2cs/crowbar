package rpc

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRefusedErrorNamesTheServerAndItsAnswer(t *testing.T) {
	err := RefusedError{Server: "crw", Status: 403, Body: "no"}

	require.EqualError(t, err, "mcp crw refused with 403: no")
	require.ErrorIs(t, err, ErrRefused)
}

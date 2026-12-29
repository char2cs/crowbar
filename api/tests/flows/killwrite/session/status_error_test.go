package session_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/session"
)

func TestStatusError_NamesTheAnswer(t *testing.T) {
	err := fmt.Errorf("fire: %w", &session.StatusError{Method: "POST", Path: "/v1/x", Status: 400, Body: []byte("no")})

	require.ErrorIs(t, err, session.ErrStatus)
	require.EqualError(t, err, "fire: POST /v1/x: status 400: no: killwrite: unexpected response status")
}

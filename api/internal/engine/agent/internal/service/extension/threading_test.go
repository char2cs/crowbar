package extension_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/extension"
)

func TestThreadingPost_AFailedSendNamesTheThread(t *testing.T) {
	failure := errors.New("no runner")

	err := extension.New(extension.Deps{Runs: &posts{err: failure}}).Post(t.Context(), "t1", "hello")

	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "t1")
}

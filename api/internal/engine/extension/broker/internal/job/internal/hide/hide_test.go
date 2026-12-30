package hide_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/hide"
)

const (
	secret = "s3cr3t/t0ken+with space?&%"
	other  = "t0ken+with space?&%and-more"
)

func shown(
	t *testing.T,
	values []string,
	pieces ...string,
) (
	text string,
) {
	t.Helper()
	out := &bytes.Buffer{}
	writer := hide.New(values, out)
	for _, piece := range pieces {
		written, err := writer.Write([]byte(piece))
		require.NoError(t, err)
		require.Equal(t, len(piece), written)
	}
	require.NoError(t, writer.Close())
	return out.String()
}

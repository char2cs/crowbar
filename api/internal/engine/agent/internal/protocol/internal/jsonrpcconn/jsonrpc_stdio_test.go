package jsonrpcconn_test

import (
	"errors"
	"io"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcconn"

	"github.com/stretchr/testify/require"
)

type closeRecorder struct {
	closed bool
	err    error
}

func (c *closeRecorder) Write(p []byte) (
	n int,
	err error,
) {
	return len(p), nil
}

func (c *closeRecorder) Read([]byte) (
	n int,
	err error,
) {
	return 0, io.EOF
}

func (c *closeRecorder) SetWriteDeadline(time.Time) error { return nil }
func (c *closeRecorder) Close() error                     { c.closed = true; return c.err }

func TestJSONRPCStdio_Close(t *testing.T) {
	inputFailure := errors.New("stdin close failed")
	outputFailure := errors.New("stdout close failed")
	tests := []struct {
		name      string
		inputErr  error
		outputErr error
		wantErrs  []error
	}{
		{name: "both close cleanly"},
		{name: "input failure is reported", inputErr: inputFailure, wantErrs: []error{inputFailure}},
		{name: "both failures are joined", inputErr: inputFailure, outputErr: outputFailure, wantErrs: []error{inputFailure, outputFailure}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertStdioClose(t, tc.inputErr, tc.outputErr, tc.wantErrs)
		})
	}
}

func assertStdioClose(
	t *testing.T,
	inputErr error,
	outputErr error,
	wantErrs []error,
) {
	t.Helper()
	in := &closeRecorder{err: inputErr}
	out := &closeRecorder{err: outputErr}

	err := jsonrpcconn.JSONRPCStdio{In: in, Out: out}.Close()

	require.True(t, in.closed)
	require.True(t, out.closed, "the output closes even when the input failed")
	if len(wantErrs) == 0 {
		require.NoError(t, err)
	}
	for _, want := range wantErrs {
		require.ErrorIs(t, err, want)
	}
}

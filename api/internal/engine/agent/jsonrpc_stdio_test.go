package agent_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type plainStdin struct{ bytes.Buffer }

func (*plainStdin) Close() error { return nil }

type fakeProcess struct {
	in  io.WriteCloser
	out io.ReadCloser
}

func (p fakeProcess) Stdin() io.WriteCloser { return p.in }

func (p fakeProcess) Stdout() io.ReadCloser { return p.out }

func (fakeProcess) Kill() error { return nil }

func TestJSONRPCStdio_WiresTheProcessPipes(t *testing.T) {
	stdin := &plainStdin{}
	stdio := agent.JSONRPCStdio(fakeProcess{in: stdin, out: io.NopCloser(strings.NewReader("out"))})

	_, err := stdio.In.Write([]byte("in"))
	require.NoError(t, err)
	got, err := io.ReadAll(stdio.Out)

	require.NoError(t, err)
	assert.Equal(t, "in", stdin.String())
	assert.Equal(t, "out", string(got))
}

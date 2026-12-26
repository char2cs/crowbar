package protocol

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type failingWriter struct{}

func (failingWriter) Write(
	_ []byte,
) (
	int,
	error,
) {
	return 0, fmt.Errorf("write error")
}

type malformedFrame struct {
	name     string
	input    string
	wantErr  error
	wantText string
}

func TestWriteMessageThenReadMessageRoundTrips(t *testing.T) {
	cases := []struct {
		name     string
		payloads []string
	}{
		{name: "single message", payloads: []string{`{"jsonrpc":"2.0","id":1}`}},
		{name: "two messages keep their boundaries", payloads: []string{
			`{"jsonrpc":"2.0","id":1,"method":"initialize"}`,
			`{"jsonrpc":"2.0","id":2,"method":"shutdown"}`,
		}},
		{name: "empty payload", payloads: []string{""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertRoundTrip(t, tc.payloads)
		})
	}
}

func assertRoundTrip(
	t *testing.T,
	payloads []string,
) {
	t.Helper()
	var buf bytes.Buffer
	for _, payload := range payloads {
		require.NoError(t, WriteMessage(&buf, []byte(payload)))
	}
	reader := bufio.NewReader(&buf)
	for _, want := range payloads {
		got, err := ReadMessage(reader)
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}
}

func TestReadMessageRejectsMalformedFrames(t *testing.T) {
	cases := []malformedFrame{
		{name: "garbage header line", input: "garbage\r\n\r\n{}"},
		{
			name:     "missing Content-Length",
			input:    "Content-Type: application/vscode-jsonrpc; charset=utf-8\r\n\r\n{}",
			wantText: "Content-Length",
		},
		{name: "non numeric length", input: "Content-Length: abc\r\n\r\n{}"},
		{name: "negative length", input: "Content-Length: -1\r\n\r\n{}"},
		{name: "truncated body", input: "Content-Length: 100\r\n\r\n{}", wantErr: io.ErrUnexpectedEOF},
		{name: "empty input", input: "", wantErr: io.EOF},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertMalformed(t, tc)
		})
	}
}

func assertMalformed(
	t *testing.T,
	frame malformedFrame,
) {
	t.Helper()
	_, err := ReadMessage(bufio.NewReader(strings.NewReader(frame.input)))
	require.Error(t, err)
	if frame.wantErr != nil {
		require.ErrorIs(t, err, frame.wantErr)
	}
	if frame.wantText != "" {
		assert.ErrorContains(t, err, frame.wantText)
	}
}

func TestReadMessageIgnoresOtherHeaders(t *testing.T) {
	input := "Content-Length: 2\r\nContent-Type: application/vscode-jsonrpc; charset=utf-8\r\n\r\n{}"
	got, err := ReadMessage(bufio.NewReader(strings.NewReader(input)))
	require.NoError(t, err)
	assert.Equal(t, []byte("{}"), got)
}

func TestWriteMessageReportsWriterFailure(t *testing.T) {
	require.Error(t, WriteMessage(failingWriter{}, []byte(`{}`)))
}

func BenchmarkReadMessage(b *testing.B) {
	const msgCount = 50
	payload := []byte(`{"jsonrpc":"2.0","id":1,"method":"textDocument/completion","params":{"textDocument":{"uri":"file:///workspace/main.go"},"position":{"line":42,"character":10}}}`)

	var raw bytes.Buffer
	for range msgCount {
		require.NoError(b, WriteMessage(&raw, payload))
	}
	framed := raw.Bytes()

	b.ResetTimer()
	b.ReportAllocs()
	for range b.N {
		readFrames(b, framed, msgCount)
	}
}

func readFrames(
	b *testing.B,
	framed []byte,
	count int,
) {
	b.Helper()
	reader := bufio.NewReader(bytes.NewReader(framed))
	for range count {
		if _, err := ReadMessage(reader); err != nil {
			b.Fatalf("ReadMessage failed: %v", err)
		}
	}
}

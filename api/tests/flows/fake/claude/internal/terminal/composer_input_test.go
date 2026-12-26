package terminal

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestComposerInputNext(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{name: "pasted prompt submitted", source: "\x1b[200~rename the helper\x1b[201~\r", want: []string{"rename the helper"}},
		{name: "newlines stay inside a paste", source: "\x1b[200~a\n\nb\x1b[201~\r", want: []string{"a\n\nb"}},
		{name: "carriage return inside a paste does not submit", source: "\x1b[200~a\rb\x1b[201~\r", want: []string{"a\rb"}},
		{name: "two prompts", source: "\x1b[200~one\x1b[201~\r\x1b[200~two\x1b[201~\r", want: []string{"one", "two"}},
		{name: "unsubmitted paste is dropped", source: "\x1b[200~one\x1b[201~", want: nil},
		{name: "empty", source: "", want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, drain(NewComposerInput(strings.NewReader(tc.source))))
		})
	}
}

func TestComposerInputReportsALoneEscapeAsAnInterrupt(t *testing.T) {
	tests := []struct {
		name      string
		send      string
		wantStops int
	}{
		{name: "a lone escape", send: "\x1b", wantStops: 1},
		{name: "an escape sequence is no interrupt", send: "\x1b[A"},
		{name: "a paste is no interrupt", send: "\x1b[200~one\x1b[201~"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer := io.Pipe()
			input := NewComposerInput(reader)
			_, err := io.WriteString(writer, tc.send)
			require.NoError(t, err)
			_, err = io.WriteString(writer, "\x1b[200~end\x1b[201~\r")
			require.NoError(t, err)
			line, open := input.Next(t.Context())
			require.True(t, open)
			require.Equal(t, "end", line)
			require.Len(t, input.Interrupts(), tc.wantStops)
			require.NoError(t, writer.Close())
		})
	}
}

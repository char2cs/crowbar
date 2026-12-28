package terminal

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake"
)

func anInputLine() *InputLine {
	return NewInputLine(NewScreen(io.Discard), fake.Composer{Suggests: map[string]string{"/co": "/cost"}})
}

func TestComposerInputNext(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   []string
	}{
		{name: "pasted prompt submitted", source: "\x1b[200~rename the helper\x1b[201~\r", want: []string{"rename the helper"}},
		{name: "newlines stay inside a paste", source: "\x1b[200~a\n\nb\x1b[201~\r", want: []string{"a\n\nb"}},
		{name: "carriage return inside a paste does not submit", source: "\x1b[200~a\rb\x1b[201~\r", want: []string{"a\rb"}},
		{name: "prompts written at once run together", source: "\x1b[200~one\x1b[201~\r\x1b[200~two\x1b[201~\r", want: []string{"onetwo"}},
		{name: "a suggestion wins over what was typed", source: "\x1b[200~/co\x1b[201~\r", want: []string{"/cost"}},
		{name: "a new line dismisses the suggestion", source: "\x1b[200~/co\n\x1b[201~\r", want: []string{"/co"}},
		{name: "a leading sigil runs a shell", source: "\x1b[200~!ls\x1b[201~\r", want: []string{"[shell] ls"}},
		{name: "a trailing backslash does not submit", source: "\x1b[200~one\\\x1b[201~\r", want: nil},
		{name: "unsubmitted paste is dropped", source: "\x1b[200~one\x1b[201~", want: nil},
		{name: "empty", source: "", want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, drain(NewComposerInput(strings.NewReader(tc.source), anInputLine())))
		})
	}
}

func TestComposerInputKeepsWhatIsTypedAroundAStatusReport(t *testing.T) {
	tests := []struct {
		name   string
		writes []string
	}{
		{name: "before the text", writes: []string{StatusReport, "\x1b[200~one\x1b[201~", "\r"}},
		{name: "between the text and the key", writes: []string{"\x1b[200~one\x1b[201~", StatusReport, "\r"}},
		{name: "right behind the key", writes: []string{"\x1b[200~one\x1b[201~", "\r" + StatusReport}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			keyboard, keys := io.Pipe()
			line := anInputLine()
			input := NewComposerInput(keyboard, line)
			reported := line.settling.ask()
			pressEach(t, keys, tc.writes)

			typed, open := input.Next(t.Context())

			require.True(t, open)
			require.Equal(t, "one", typed)
			<-reported
			require.Empty(t, input.Interrupts())
		})
	}
}

func TestComposerInputReportsALoneEscapeAsAnInterrupt(t *testing.T) {
	tests := []struct {
		name      string
		send      string
		wantStops int
		wantLine  string
	}{
		{name: "a lone escape", send: "\x1b", wantStops: 1, wantLine: "end"},
		{name: "an escape sequence is no interrupt", send: "\x1b[A", wantLine: "end"},
		{name: "a paste is no interrupt", send: "\x1b[200~one\x1b[201~", wantLine: "oneend"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader, writer := io.Pipe()
			input := NewComposerInput(reader, anInputLine())
			_, err := io.WriteString(writer, tc.send)
			require.NoError(t, err)
			_, err = io.WriteString(writer, "\x1b[200~end\x1b[201~\r")
			require.NoError(t, err)
			line, open := input.Next(t.Context())
			require.True(t, open)
			require.Equal(t, tc.wantLine, line)
			require.Len(t, input.Interrupts(), tc.wantStops)
			require.NoError(t, writer.Close())
		})
	}
}

func pressEach(
	t *testing.T,
	keys io.Writer,
	writes []string,
) {
	t.Helper()
	for _, write := range writes {
		_, err := io.WriteString(keys, write)
		require.NoError(t, err)
	}
}

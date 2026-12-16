package main

import (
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

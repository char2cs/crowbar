package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseLastOSC7(t *testing.T) {
	tests := []struct {
		name      string
		chunk     string
		want      string
		wantFound bool
	}{
		{name: "bel terminated", chunk: "\x1b]7;file:///a/b\x07", want: "/a/b", wantFound: true},
		{name: "string terminated", chunk: "\x1b]7;file:///st/terminated\x1b\\", want: "/st/terminated", wantFound: true},
		{name: "the last sequence wins", chunk: "\x1b]7;file:///old/dir\x07\x1b]7;file:///new/dir\x07", want: "/new/dir", wantFound: true},
		{name: "surrounding output is ignored", chunk: "hi\x1b]7;file://host/x\x07tail", want: "/x", wantFound: true},
		{name: "unterminated", chunk: "\x1b]7;file:///never/terminated"},
		{name: "other scheme", chunk: "\x1b]7;http://example.com/x\x07"},
		{name: "no path", chunk: "\x1b]7;file://\x07"},
		{name: "malformed uri", chunk: "\x1b]7;file://h/%zz\x07"},
		{name: "no sequence", chunk: "plain output"},
		{name: "a bad sequence does not hide an earlier good one", chunk: "\x1b]7;file:///good\x07\x1b]7;http://x/y\x07", want: "/good", wantFound: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := parseLastOSC7([]byte(tt.chunk))

			assert.Equal(t, tt.wantFound, found)
			assert.Equal(t, tt.want, got)
		})
	}
}

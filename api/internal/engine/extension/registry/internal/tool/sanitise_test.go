package tool_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/tool"
)

func TestSanitise(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "plain text is kept", in: "Read the review scope.", want: "Read the review scope."},
		{name: "newline and tab are kept", in: "a\nb\tc", want: "a\nb\tc"},
		{name: "control characters are stripped", in: "a\x00b\x1bc\rd\x7fe", want: "abcde"},
		{name: "bidi overrides are stripped", in: "a\u202eb\u202ac\u2066d\u2069e", want: "abcde"},
		{name: "tag characters are stripped", in: "a\U000E0041b\U000E007Fc", want: "abc"},
		{name: "ordinary unicode is kept", in: "naïve 日本語 ✓", want: "naïve 日本語 ✓"},
		{name: "empty stays empty", in: "", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tool.Sanitise(tt.in))
		})
	}
}

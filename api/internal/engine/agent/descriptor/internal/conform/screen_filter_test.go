package conform

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScreenFilter_StripsTerminalControlSequences(t *testing.T) {
	cases := map[string]struct {
		raw  string
		want string
	}{
		"plain text":           {"ready", "ready"},
		"colour becomes space": {"\x1b[31mred\x1b[0m", " red "},
		"window title":         {"\x1b]0;title\x07body", "body"},
		"charset switch":       {"a\x1b(Bb", "ab"},
		"runs of blanks":       {"a \t\r b", "a b"},
		"newlines are kept":    {"a\nb", "a\nb"},
	}
	filter := newScreenFilter()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, filter.text(tc.raw))
		})
	}
}

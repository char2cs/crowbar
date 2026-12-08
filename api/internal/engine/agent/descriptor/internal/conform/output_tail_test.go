package conform

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTail_KeepsTheEndOfALongText(t *testing.T) {
	cases := map[string]struct {
		text  string
		limit int
		want  string
	}{
		"short":        {"  hello  ", 10, "hello"},
		"exact":        {"hello", 5, "hello"},
		"long":         {"hello world", 5, "…world"},
		"trims first":  {"\n\nabc\n", 3, "abc"},
		"empty":        {"", 4, ""},
		"zero allowed": {"abc", 0, "…"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, tail(tc.text, tc.limit))
		})
	}
}

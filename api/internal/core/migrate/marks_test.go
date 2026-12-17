package migrate

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarks_Done(t *testing.T) {
	marks := Marks{"a": {"x": 1}, "empty": nil}
	cases := []struct {
		key  string
		want bool
	}{
		{key: "a", want: true},
		{key: "empty", want: true},
		{key: "missing", want: false},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			assert.Equal(t, tc.want, marks.Done(tc.key))
		})
	}
}

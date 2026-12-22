package late_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/late"
)

func TestLate_GetReturnsWhatWasBound(t *testing.T) {
	tests := []struct {
		name  string
		binds []string
		want  string
		err   error
	}{
		{name: "nothing bound", err: late.Unbound{}},
		{name: "one bind", binds: []string{"a"}, want: "a"},
		{name: "the last bind wins", binds: []string{"a", "b"}, want: "b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var value late.Late[string]
			for _, bind := range tc.binds {
				value.Bind(bind)
			}

			got, err := value.Get()

			assert.Equal(t, tc.want, got)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}

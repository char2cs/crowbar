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
		{name: "nothing bound", err: late.ErrUnbound},
		{name: "one bind", binds: []string{"a"}, want: "a"},
		{name: "the last bind wins", binds: []string{"a", "b"}, want: "b"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := boundWith(tc.binds).Get()

			assert.Equal(t, tc.want, got)
			assert.ErrorIs(t, err, tc.err)
		})
	}
}

func boundWith(
	binds []string,
) (
	value *late.Late[string],
) {
	value = &late.Late[string]{}
	for _, bind := range binds {
		value.Bind(bind)
	}
	return value
}

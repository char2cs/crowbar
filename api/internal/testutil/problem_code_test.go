package testutil

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestCodeOf(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want problem.Code
	}{
		{name: "nil error has no code", err: nil, want: ""},
		{name: "plain error maps to the problem package default", err: errors.New("boom"), want: problem.CodeOf(errors.New("boom"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, CodeOf(tt.err))
		})
	}
}

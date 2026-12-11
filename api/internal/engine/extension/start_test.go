package extension_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStart(t *testing.T) {
	compileFailure := errors.New("cannot compile")
	tests := []struct {
		name         string
		compileErr   error
		calls        int
		wantCompiles int
		wantOpened   int
		wantErr      error
	}{
		{"compiles and opens once for a run of calls", nil, 3, 1, 1, nil},
		{"reports a component that cannot compile", compileFailure, 1, 1, 0, compileFailure},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.compiles = 0
			r.guest.compileErr = tt.compileErr

			err := r.callTimes(t, tt.calls)

			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.wantCompiles, r.guest.compiles)
			require.Equal(t, tt.wantOpened, r.guest.instances())
		})
	}
}

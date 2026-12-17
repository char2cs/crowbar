package killwrite

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPoint_Acknowledged(t *testing.T) {
	errFire := errors.New("fire")
	never := func(error) bool { return false }
	tests := []struct {
		name    string
		point   Point
		fireErr error
		want    bool
	}{
		{name: "no error acknowledges by default", point: Point{}, want: true},
		{name: "an error does not by default", point: Point{}, fireErr: errFire},
		{name: "a custom rule wins", point: Point{Acks: never}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.point.acknowledged(tc.fireErr))
		})
	}
}

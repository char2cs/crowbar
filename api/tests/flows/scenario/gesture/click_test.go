package gesture_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/gesture"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestClickValidate(t *testing.T) {
	tests := []struct {
		name    string
		click   gesture.Click
		wantErr error
	}{
		{name: "target only", click: gesture.Click{Target: "projects-retry"}},
		{name: "right button", click: gesture.Click{Target: "row", Button: gesture.ButtonRight}},
		{name: "double", click: gesture.Click{Target: "row", Count: 2}},
		{name: "no target", click: gesture.Click{Button: gesture.ButtonLeft}, wantErr: kind.ErrMissingField},
		{name: "unknown button", click: gesture.Click{Target: "row", Button: "middle"}, wantErr: gesture.ErrUnknownButton},
		{name: "too many clicks", click: gesture.Click{Target: "row", Count: 3}, wantErr: gesture.ErrBadClickCount},
		{name: "negative clicks", click: gesture.Click{Target: "row", Count: -1}, wantErr: gesture.ErrBadClickCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.click.Validate(), tc.wantErr)
		})
	}
}

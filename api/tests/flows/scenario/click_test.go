package scenario_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestClickValidate(t *testing.T) {
	tests := []struct {
		name    string
		click   scenario.Click
		wantErr error
	}{
		{name: "target only", click: scenario.Click{Target: "projects-retry"}},
		{name: "right button", click: scenario.Click{Target: "row", Button: scenario.ButtonRight}},
		{name: "double", click: scenario.Click{Target: "row", Count: 2}},
		{name: "no target", click: scenario.Click{Button: scenario.ButtonLeft}, wantErr: scenario.ErrMissingField},
		{name: "unknown button", click: scenario.Click{Target: "row", Button: "middle"}, wantErr: scenario.ErrUnknownButton},
		{name: "too many clicks", click: scenario.Click{Target: "row", Count: 3}, wantErr: scenario.ErrBadClickCount},
		{name: "negative clicks", click: scenario.Click{Target: "row", Count: -1}, wantErr: scenario.ErrBadClickCount},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.click.Validate(), tc.wantErr)
		})
	}
}

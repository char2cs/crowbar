package scenario_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

func TestGetUntilValidate(t *testing.T) {
	call := func(
		action string,
		expect map[string]any,
		contains map[string]any,
	) scenario.Call {
		return scenario.Call{Action: action, Expect: expect, Contains: contains}
	}
	tests := []struct {
		name    string
		until   scenario.GetUntil
		wantErr error
	}{
		{name: "expect with deadline", until: scenario.GetUntil{Call: call("thread.get", map[string]any{"working": false}, nil), Deadline: time.Second}},
		{name: "contains with deadline", until: scenario.GetUntil{Call: call("thread.row.list", nil, map[string]any{"/rows": []any{}}), Deadline: time.Second}},
		{name: "ordered with deadline", until: scenario.GetUntil{Call: scenario.Call{Action: "thread.row.list", Ordered: map[string]any{"/rows": []any{}}}, Deadline: time.Second}},
		{name: "no action", until: scenario.GetUntil{Call: call("", map[string]any{"a": 1}, nil), Deadline: time.Second}, wantErr: scenario.ErrMissingField},
		{name: "no deadline", until: scenario.GetUntil{Call: call("thread.get", map[string]any{"a": 1}, nil)}, wantErr: scenario.ErrNoDeadline},
		{name: "nothing to wait for", until: scenario.GetUntil{Call: call("thread.get", nil, nil), Deadline: time.Second}, wantErr: scenario.ErrNoCondition},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.until.Validate(), tc.wantErr)
		})
	}
}

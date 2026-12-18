package invoke_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestGetUntilValidate(t *testing.T) {
	call := func(
		action string,
		expect map[string]any,
		contains map[string]any,
	) invoke.Call {
		return invoke.Call{Action: action, Expect: expect, Contains: contains}
	}
	tests := []struct {
		name    string
		until   invoke.GetUntil
		wantErr error
	}{
		{name: "expect with deadline", until: invoke.GetUntil{Call: call("thread.get", map[string]any{"working": false}, nil), Deadline: time.Second}},
		{name: "contains with deadline", until: invoke.GetUntil{Call: call("thread.row.list", nil, map[string]any{"/rows": []any{}}), Deadline: time.Second}},
		{name: "ordered with deadline", until: invoke.GetUntil{Call: invoke.Call{Action: "thread.row.list", Ordered: map[string]any{"/rows": []any{}}}, Deadline: time.Second}},
		{name: "no action", until: invoke.GetUntil{Call: call("", map[string]any{"a": 1}, nil), Deadline: time.Second}, wantErr: kind.ErrMissingField},
		{name: "no deadline", until: invoke.GetUntil{Call: call("thread.get", map[string]any{"a": 1}, nil)}, wantErr: invoke.ErrNoDeadline},
		{name: "nothing to wait for", until: invoke.GetUntil{Call: call("thread.get", nil, nil), Deadline: time.Second}, wantErr: invoke.ErrNoCondition},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.until.Validate(), tc.wantErr)
		})
	}
}

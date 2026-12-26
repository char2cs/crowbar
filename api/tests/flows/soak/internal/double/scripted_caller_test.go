package double_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestScriptedCallerAnswersByActionAndRecordsCalls(t *testing.T) {
	tests := []struct {
		name    string
		action  string
		want    string
		wantErr error
	}{
		{"known action", "space.list", `{"data":[1]}`, nil},
		{"unknown action", "other", `{"data":{}}`, nil},
		{"failing action", "bad", "", double.ErrScripted},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			caller := &double.ScriptedCaller{Answers: map[string]string{"space.list": "[1]"}, Failing: "bad"}
			response, err := caller.Call(context.Background(), tc.action, nil)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, string(response.Body))
			require.Equal(t, []string{tc.action}, caller.Seen())
		})
	}
}

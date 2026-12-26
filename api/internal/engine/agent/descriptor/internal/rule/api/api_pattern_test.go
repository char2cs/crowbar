package api_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
)

func TestAPIPattern_RejectsHeaderNamesAndPathsOutsideTheGrammar(t *testing.T) {
	testCases := []struct {
		name    string
		header  string
		path    string
		wantMsg string
	}{
		{"header name with a space", "bad name", "token", "invalid header name or path"},
		{"header path with a dash", "Authorization", "token-value", "invalid header name or path"},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withWebsocket(valid())
			d.Runtime.API.ConnectMap.Headers = map[string]string{tc.header: tc.path}

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestAPIPattern_AcceptsAPlainHeaderFromConnectOutput(t *testing.T) {
	d := withWebsocket(valid())
	d.Runtime.API.ConnectMap.Headers = map[string]string{"Authorization": "token"}

	require.NoError(t, rule.Apply(d))
}

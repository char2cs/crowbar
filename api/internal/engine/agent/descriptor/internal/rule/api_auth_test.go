package rule_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

func TestAPIAuth_RejectsAnAuthSourceThatIsNotAnEnvNameOrAReadablePath(t *testing.T) {
	testCases := []struct {
		name    string
		auth    spec.AuthSpec
		wantMsg string
	}{
		{
			"both bearer sources",
			spec.AuthSpec{BearerEnv: "TOKEN", BearerPath: "token"},
			"pick one",
		},
		{
			"a lower-case env name",
			spec.AuthSpec{BearerEnv: "token"},
			"must name an environment variable",
		},
		{
			"a path with a character outside the connect grammar",
			spec.AuthSpec{BearerPath: "token-value"},
			"must be a path into connect output",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withHTTP(valid())
			d.Runtime.API.Auth = tc.auth

			err := rule.Apply(d)

			require.ErrorIs(t, err, rule.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestAPIAuth_AcceptsAnEnvNameAndAPathIntoConnectOutput(t *testing.T) {
	env := withHTTP(valid())
	env.Runtime.API.Auth = spec.AuthSpec{BearerEnv: "CROWBAR_TOKEN"}
	require.NoError(t, rule.Apply(env))

	path := withHTTP(valid())
	path.Runtime.API.Auth = spec.AuthSpec{BearerPath: "token"}
	require.NoError(t, rule.Apply(path))
}

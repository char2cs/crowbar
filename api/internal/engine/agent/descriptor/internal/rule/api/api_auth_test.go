package api_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/event"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/runtimespec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestAPIAuth_RejectsAnAuthSourceThatIsNotAnEnvNameOrAReadablePath(t *testing.T) {
	testCases := []struct {
		name    string
		auth    api.AuthSpec
		wantMsg string
	}{
		{
			"both bearer sources",
			api.AuthSpec{BearerEnv: "TOKEN", BearerPath: "token"},
			"pick one",
		},
		{
			"a lower-case env name",
			api.AuthSpec{BearerEnv: "token"},
			"must name an environment variable",
		},
		{
			"a path with a character outside the connect grammar",
			api.AuthSpec{BearerPath: "token-value"},
			"must be a path into connect output",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			d := withHTTP(valid())
			d.Runtime.API.Auth = tc.auth

			err := rule.Apply(d)

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}

func TestAPIAuth_AcceptsAnEnvNameAndAPathIntoConnectOutput(t *testing.T) {
	env := withHTTP(valid())
	env.Runtime.API.Auth = api.AuthSpec{BearerEnv: "CROWBAR_TOKEN"}
	require.NoError(t, rule.Apply(env))

	path := withHTTP(valid())
	path.Runtime.API.Auth = api.AuthSpec{BearerPath: "token"}
	require.NoError(t, rule.Apply(path))
}

func valid() (d *spec.Descriptor) {
	d = &spec.Descriptor{ID: "probe"}
	d.Spawn.Cmd = "probe-cli"
	d.Spawn.InteractiveRequired = true
	d.Runtime.Hooks.Format = "json"
	d.Events = map[string]event.Spec{
		runtimespec.HookSessionStart: {In: wire.Ref{"SessionStart"}, Map: wire.FieldMap{"session_id": expr.Paths("session_id")}},
		runtimespec.HookTurnStop:     {In: wire.Ref{"Stop"}, Map: wire.FieldMap{"message": expr.Paths("last")}},
	}
	return d
}

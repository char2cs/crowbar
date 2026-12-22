package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
)

func TestEngineFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture arrange.EngineFixture
		wantErr error
	}{
		{name: "all listeners", fixture: arrange.EngineFixture{Listen: []condition.Listener{"unix", "tcp", "tls"}}},
		{name: "none", wantErr: arrange.ErrNoListener},
		{name: "owned by the app", fixture: arrange.EngineFixture{Owner: arrange.OwnerApp}},
		{name: "unknown owner", fixture: arrange.EngineFixture{Owner: "harness"}, wantErr: arrange.ErrUnknownOwner},
		{name: "owned with listeners", fixture: arrange.EngineFixture{Owner: arrange.OwnerApp, Listen: []condition.Listener{"tcp"}}, wantErr: arrange.ErrOwnedListener},
		{name: "unknown", fixture: arrange.EngineFixture{Listen: []condition.Listener{"quic"}}, wantErr: condition.ErrUnknownListener},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}

func TestAppOwnsEngine(t *testing.T) {
	tests := []struct {
		name  string
		given []arrange.Fixture
		want  bool
	}{
		{name: "nothing declared"},
		{name: "a listener", given: []arrange.Fixture{{Engine: &arrange.EngineFixture{Listen: []condition.Listener{"unix"}}}}},
		{name: "the app", given: []arrange.Fixture{{Space: "main"}, {Engine: &arrange.EngineFixture{Owner: arrange.OwnerApp}}}, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, arrange.AppOwnsEngine(tc.given))
		})
	}
}

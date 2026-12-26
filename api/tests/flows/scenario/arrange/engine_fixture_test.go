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
		{name: "owned with lost streams", fixture: arrange.EngineFixture{Owner: arrange.OwnerApp, LostStreams: 2}},
		{name: "lost streams without an owner", fixture: arrange.EngineFixture{Listen: []condition.Listener{"unix"}, LostStreams: 2}, wantErr: arrange.ErrLostStreams},
		{name: "a negative number of lost streams", fixture: arrange.EngineFixture{Owner: arrange.OwnerApp, LostStreams: -1}, wantErr: arrange.ErrLostStreams},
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

func TestLostStreamsOf(t *testing.T) {
	given := []arrange.Fixture{{Space: "main"}, {Engine: &arrange.EngineFixture{Owner: arrange.OwnerApp, LostStreams: 3}}}
	require.Equal(t, 3, arrange.LostStreamsOf(given))
	require.Zero(t, arrange.LostStreamsOf(given[:1]))
}

package arrange_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestHostFixtureValidate(t *testing.T) {
	tests := []struct {
		name    string
		fixture arrange.HostFixture
		wantErr error
	}{
		{name: "named", fixture: arrange.HostFixture{Name: "remote-1", TLS: true}},
		{name: "built from develop", fixture: arrange.HostFixture{Name: "old", Build: arrange.BuildDevelopRelease}},
		{name: "paired with the app", fixture: arrange.HostFixture{Name: "old", TLS: true, Paired: true}},
		{name: "paired without tls", fixture: arrange.HostFixture{Name: "old", Paired: true}, wantErr: arrange.ErrPairedWithoutTLS},
		{name: "unknown build", fixture: arrange.HostFixture{Name: "old", Build: "develop-nightly"}, wantErr: arrange.ErrUnknownBuild},
		{name: "unnamed", wantErr: kind.ErrMissingField},
		{name: "a dot in the name", fixture: arrange.HostFixture{Name: "a.b"}, wantErr: kind.ErrInvalidName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.fixture.Validate(), tc.wantErr)
		})
	}
}

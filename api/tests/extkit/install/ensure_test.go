package install_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
)

func TestEnsureOn(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	tests := []struct {
		name     string
		subject  manifest.Subject
		wantCode int
	}{
		{name: "an installed subject is only enabled", subject: manifest.Subject{ID: "sample", Package: crowbar.BadPackage}},
		{name: "a missing subject is installed first", subject: manifest.Subject{ID: "other", Package: "other-1.0.0.crowbar-ext"}},
		{
			name:     "a package the engine refuses",
			subject:  manifest.Subject{ID: "other", Package: crowbar.BadPackage},
			wantCode: crowbar.BadCode,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireExitCode(t, install.EnsureOn(ctx, sess, tt.subject), tt.wantCode)
		})
	}
}

func requireExitCode(
	t *testing.T,
	err error,
	code int,
) {
	t.Helper()
	if code == 0 {
		require.NoError(t, err)
		return
	}
	var exit *cli.ExitError
	require.ErrorAs(t, err, &exit)
	require.Equal(t, code, exit.Code)
}

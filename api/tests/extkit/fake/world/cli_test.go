package world_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
)

func TestFakeCLI(t *testing.T) {
	ctx, sess, subject := fake.Subject(t, "")
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
	}{
		{name: "install", args: []string{"ext", "install", subject.Package}, wantStdout: `"id":"sample"`},
		{name: "list", args: []string{"ext", "list"}, wantStdout: `"version":"1.0.0"`},
		{name: "uninstall", args: []string{"ext", "uninstall", subject.ID}, wantStdout: `"state":"removed"`},
		{name: "a package that cannot be read", args: []string{"ext", "install", "absent.crowbar-ext"}, wantCode: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := sess.CLI().Run(ctx, tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.wantCode, result.Code)
			require.Contains(t, result.Stdout, tt.wantStdout)
		})
	}
}

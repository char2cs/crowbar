package ext

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewSession(t *testing.T) {
	t.Setenv("CROWBAR_HOME", t.TempDir())
	tests := []struct {
		name string
		json string
		want string
	}{
		{name: "text output by default", json: "false", want: "quill 1.0.0 off\n"},
		{name: "json output on request", json: "true", want: "{\"id\":\"quill\",\"state\":\"off\",\"version\":\"1.0.0\"}\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "x"}
			cmd.Flags().Bool(flagJSON, false, "")
			require.NoError(t, cmd.Flags().Set(flagJSON, tt.json))
			var out strings.Builder
			cmd.SetOut(&out)

			deps, err := newSession(cmd)
			require.NoError(t, err)
			require.NoError(t, deps.report("quill", "1.0.0", "off"))

			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestNewSession_RejectsAMissingJSONFlag(t *testing.T) {
	t.Setenv("CROWBAR_HOME", t.TempDir())

	_, err := newSession(&cobra.Command{Use: "x"})

	require.ErrorIs(t, err, errUsage)
}

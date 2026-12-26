package invoke_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/invoke"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

func TestRelinkDecode(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		want    invoke.Relink
		wantErr error
	}{
		{name: "a bare path", text: `"${repo.app.path}"`, want: invoke.Relink{Path: "${repo.app.path}"}},
		{name: "a path and where it points", text: `{path: a, to: b}`, want: invoke.Relink{Path: "a", To: "b"}},
		{name: "no path", text: `{to: b}`, want: invoke.Relink{To: "b"}, wantErr: kind.ErrMissingField},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got invoke.Relink
			require.NoError(t, yaml.Unmarshal([]byte(tc.text), &got))
			require.Equal(t, tc.want, got)
			require.ErrorIs(t, got.Validate(), tc.wantErr)
		})
	}
}

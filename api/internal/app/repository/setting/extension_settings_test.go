package setting_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
)

func TestExtensionSettingsGet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		write     []domainsetting.Value
		key       string
		space     string
		wantFound bool
		wantRaw   string
	}{
		{"missing key", nil, "git.a", "", false, ""},
		{"global value", []domainsetting.Value{value("git.a", "", "g")}, "git.a", "", true, "g"},
		{"space value", []domainsetting.Value{value("git.a", "s1", "s")}, "git.a", "s1", true, "s"},
		{"other space", []domainsetting.Value{value("git.a", "s1", "s")}, "git.a", "s2", false, ""},
		{"reset marker", []domainsetting.Value{{Key: "git.a", Reset: true}}, "git.a", "", false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s, ext, _ := newRepos(t)
			writeAll(t, s, tc.write)

			got, found, err := ext.Get(context.Background(), domainsetting.Key(tc.key), tc.space)

			require.NoError(t, err)
			assert.Equal(t, tc.wantFound, found)
			assert.Equal(t, tc.wantRaw, got.Raw)
		})
	}
}

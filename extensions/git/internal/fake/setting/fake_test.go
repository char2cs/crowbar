package setting_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
)

func TestSettingsGet(t *testing.T) {
	cases := []struct {
		name      string
		key       string
		wantValue string
		wantFound bool
	}{
		{name: "stored key", key: "forge.poll", wantValue: "true", wantFound: true},
		{name: "unset key", key: "other"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			settings := setting.NewSettings()
			settings.Put("forge.poll", "true")
			value, found := settings.Get(tc.key)
			expect.Equal(t, value, tc.wantValue)
			expect.Equal(t, found, tc.wantFound)
		})
	}
}

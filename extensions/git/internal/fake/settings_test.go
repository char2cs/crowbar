package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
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
			settings := fake.NewSettings()
			settings.Put("forge.poll", "true")
			value, found := settings.Get(tc.key)
			requireEqual(t, value, tc.wantValue)
			requireEqual(t, found, tc.wantFound)
		})
	}
}

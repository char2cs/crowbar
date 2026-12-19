package setting_test

import (
	"testing"

	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	fakesetting "github.com/char2cs/crowbar/extensions/git/internal/fake/setting"
	setting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	"go.bytecodealliance.org/cm"
)

func tableOf(source *fakesetting.Settings) setting.Imports {
	return setting.Imports{
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := source.Get(key)
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}

func requireEqual[T comparable](
	t *testing.T,
	got T,
	want T,
) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestReaderGetReturnsTheValueAndWhetherItWasFound(t *testing.T) {
	source := fakesetting.NewSettings()
	source.Put("git.showGitStatusInFileTree", "false")
	source.Put("git.empty", "")
	reader := setting.New(tableOf(source))
	cases := []struct {
		name      string
		key       string
		wantValue string
		wantFound bool
	}{
		{"set", "git.showGitStatusInFileTree", "false", true},
		{"set to empty", "git.empty", "", true},
		{"unset", "git.compactGitStatusBadges", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			value, found := reader.Get(tc.key)
			requireEqual(t, value, tc.wantValue)
			requireEqual(t, found, tc.wantFound)
		})
	}
}

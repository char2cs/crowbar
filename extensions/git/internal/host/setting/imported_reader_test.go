package setting_test

import (
	"testing"
	"unsafe"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"go.bytecodealliance.org/cm"

	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	setting "github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	fakesetting "github.com/char2cs/crowbar/extensions/git/tests/fake/setting"
)

func tableOf(source *fakesetting.Fake) setting.Imports {
	return setting.Imports{
		Release: handover.Free,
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

func TestGetReleasesTheHostTextOnce(t *testing.T) {
	freed := released{}
	reader := setting.New(setting.Imports{
		Release: freed.release,
		Get: func(string) cm.Option[types.JSON] {
			return cm.Some(types.JSON(handed("true")))
		},
	})
	if value, found := reader.Get("git.a"); !found || value != "true" {
		t.Fatalf("value = %q found = %v", value, found)
	}
	freed.requireOnce(t, 1)
}

type released map[unsafe.Pointer]int

func (r released) release(held unsafe.Pointer) {
	r[held]++
}

func (r released) requireOnce(
	t *testing.T,
	want int,
) {
	t.Helper()
	if len(r) != want {
		t.Fatalf("released %d buffers, want %d", len(r), want)
	}
	for _, times := range r {
		if times != 1 {
			t.Fatalf("a buffer was released %d times", times)
		}
	}
}

func handed(text string) string {
	return string([]byte(text))
}

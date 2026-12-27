package decorate_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/host/storage/markstore"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	kv "github.com/char2cs/crowbar/extensions/git/internal/host/storage/kv"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	witsettings "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/settings"
	witstorage "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/storage"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate"
	decoratecheckout "github.com/char2cs/crowbar/extensions/git/internal/decorate/checkout"
	"github.com/char2cs/crowbar/extensions/git/internal/decorate/mark"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/host/setting"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/decorate"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	fakestorage "github.com/char2cs/crowbar/extensions/git/tests/fake/storage"
)

type (
	outcome      = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]
	getResult    = cm.Result[witstorage.OptionEntryShape, cm.Option[witstorage.Entry], witstorage.Error]
	setResult    = cm.Result[witstorage.ErrorShape, uint64, witstorage.Error]
	deleteResult = cm.Result[witstorage.Error, struct{}, witstorage.Error]
	listResult   = cm.Result[witstorage.ErrorShape, cm.List[string], witstorage.Error]
)

type screen struct {
	shown map[string]struct{}
}

func (s *screen) key(
	target witdecorations.Target,
	surfaceName string,
) string {
	switch {
	case target.Folder() != nil:
		return "folder:" + *target.Folder() + " " + surfaceName
	case target.Thread() != nil:
		return "thread:" + *target.Thread() + " " + surfaceName
	}
	file := target.File()
	return "file:" + file[0] + file[1] + " " + surfaceName
}

func (s *screen) imports() surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			_ cm.List[witdecorations.Decoration],
		) outcome {
			s.shown[s.key(target, surfaceName)] = struct{}{}
			return cm.OK[outcome](struct{}{})
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) outcome {
			delete(s.shown, s.key(target, surfaceName))
			return cm.OK[outcome](struct{}{})
		},
	}
}

func storeOver(store *fakestorage.Storage) kv.Imports {
	return kv.Imports{
		Release: handover.Free,
		Get: func(key string) getResult {
			entry, found, _ := store.Get(key)
			if !found {
				return cm.OK[getResult](cm.None[witstorage.Entry]())
			}
			return cm.OK[getResult](cm.Some(witstorage.Entry{Value: cm.ToList(entry.Value), Revision: entry.Revision}))
		},
		Set: func(
			key string,
			value cm.List[uint8],
			ifRevision cm.Option[uint64],
		) setResult {
			revision, err := store.Set(key, value.Slice(), ifRevision.Some())
			if err != nil {
				return cm.Err[setResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[setResult](revision)
		},
		Delete: func(
			key string,
			ifRevision cm.Option[uint64],
		) deleteResult {
			if err := store.Delete(key, ifRevision.Some()); err != nil {
				return cm.Err[deleteResult](types.ErrorFailed(err.Error()))
			}
			return cm.OK[deleteResult](struct{}{})
		},
		List: func(prefix string) listResult {
			keys, _ := store.List(prefix)
			return cm.OK[listResult](cm.ToList(keys))
		},
	}
}

func settingsOver(values map[string]string) setting.Imports {
	return setting.Imports{
		Release: handover.Free,
		Get: func(key string) cm.Option[witsettings.JSON] {
			value, found := values[key]
			if !found {
				return cm.None[witsettings.JSON]()
			}
			return cm.Some(witsettings.JSON(value))
		},
	}
}

func checkout() decoratecheckout.Checkout {
	board := mark.NewBoard(1)
	board.Add(mark.Entry{Path: "a.go", Kind: mark.KindModified})
	return decoratecheckout.Checkout{
		Space:  "space",
		Folder: "f1",
		Path:   "/w",
		Place:  decoratecheckout.Place{Repo: "crowbar", Parent: "main", Branch: "feat"},
		Added:  2,
		Marks:  board,
	}
}

type refreshCase struct {
	name     string
	settings map[string]string
	want     []string
}

func (s *screen) keys() (keys []string) {
	keys = make([]string, 0, len(s.shown))
	for key := range s.shown {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (tc refreshCase) run(t *testing.T) {
	display := &screen{shown: map[string]struct{}{}}
	store := fakestorage.NewStorage(fault.NewFaults())
	deps := wire.NewDeps(wire.Ports{
		Decorations: decoration.NewDecorate(display.imports()),
		Settings:    setting.New(settingsOver(tc.settings)),
		Marked:      markstore.New(storeOver(store)),
	})
	if err := decorate.New(deps).Refresh(checkout(), []string{"t1"}); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if got := display.keys(); !reflect.DeepEqual(got, tc.want) {
		t.Fatalf("shown = %v, want %v", got, tc.want)
	}
}

func TestDepsDriveTheDecorateServiceOverHostPorts(t *testing.T) {
	cases := []refreshCase{
		{
			name: "status badges shown",
			want: []string{"file:space/w/a.go row.badges", "folder:f1 row.subtitle", "thread:t1 thread-header.chips"},
		},
		{
			name:     "status badges off",
			settings: map[string]string{"git.showGitStatusInFileTree": "false"},
			want:     []string{"folder:f1 row.subtitle", "thread:t1 thread-header.chips"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestDepsRecordBadgedFilesInStorage(t *testing.T) {
	display := &screen{shown: map[string]struct{}{}}
	store := fakestorage.NewStorage(fault.NewFaults())
	deps := wire.NewDeps(wire.Ports{
		Decorations: decoration.NewDecorate(display.imports()),
		Settings:    setting.New(settingsOver(nil)),
		Marked:      markstore.New(storeOver(store)),
	})
	if err := decorate.New(deps).Refresh(checkout(), nil); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	entry, found, err := store.Get("badged/f1")
	recorded := found && string(entry.Value) == `["/w/a.go"]`
	if err != nil || !recorded {
		t.Fatalf("entry = %q found = %v err = %v", entry.Value, found, err)
	}
}

package ignore_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	surface "github.com/char2cs/crowbar/extensions/git/internal/host/decoration/surface"
	spec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	entry "github.com/char2cs/crowbar/extensions/git/internal/host/fs/entry"
	listing "github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"

	"go.bytecodealliance.org/cm"

	witdecorations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/decorations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/port"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/ignore/internal/badge"
)

var (
	_ badge.Index = hostfolder.Reader(nil)
	_ wire.Pusher = hostfolder.Reviser(nil)
)

type patternPush struct {
	space    string
	key      string
	patterns []string
}

type folders struct {
	listed  []spec.Folder
	pushed  []patternPush
	failure error
}

func (f *folders) List(space string) (
	listed []spec.Folder,
	err error,
) {
	return f.listed, f.failure
}

func (f *folders) SetIgnorePatterns(
	space string,
	key string,
	patterns []string,
) error {
	f.pushed = append(f.pushed, patternPush{space: space, key: key, patterns: patterns})
	return f.failure
}

func TestDepsDriveTheSyncerOverHostPorts(t *testing.T) {
	source := repoFolders()
	deps := wire.NewDeps(wire.Ports{
		Index:       source,
		Pusher:      source,
		Files:       disk{failure: problem.Error{Kind: problem.KindNotFound}},
		Git:         &git{result: cli.Result{ExitCode: 128}},
		Decorations: (&screen{}).imports(),
	})
	checkout := listing.Checkout{Key: "repo:/r", Root: "/r", Kind: listing.KindRepo, BadgeKey: "repo:/r"}
	if err := ignore.New(deps).Sync("space", checkout); err == nil {
		t.Fatal("sync of a checkout whose directory is missing succeeded")
	}
	deps.Runner = wire.NewRunner(&git{})
	if err := ignore.New(deps).Sync("space", checkout); err != nil {
		t.Fatalf("sync: %v", err)
	}
	want := []patternPush{{space: "space", key: "repo:/r", patterns: []string{"!/.git/", "!/.git/**"}}}
	if !reflect.DeepEqual(source.pushed, want) {
		t.Fatalf("pushed = %+v, want %+v", source.pushed, want)
	}
}

func repoFolders() *folders {
	return &folders{listed: []spec.Folder{{ID: "f1", Spec: spec.Spec{Key: "repo:/r"}}}}
}

type disk struct {
	content []byte
	entries []entry.Entry
	failure error
}

func (d disk) Read(
	path string,
	offset uint64,
	length uint32,
) (
	data []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadFile(path string) (
	content []byte,
	err error,
) {
	return d.content, d.failure
}

func (d disk) ReadDir(path string) (
	entries []entry.Entry,
	err error,
) {
	return d.entries, d.failure
}

func (d disk) Stat(path string) (
	item port.Entry,
	err error,
) {
	return port.Entry{}, d.failure
}

func (d disk) Remove(path string) error {
	return d.failure
}

type screen struct {
	sets    []shown
	clears  []shown
	failure *types.Error
}

func (s *screen) imports() surface.Imports {
	return surface.Imports{
		Release: handover.Free,
		Set: func(
			target witdecorations.Target,
			surfaceName string,
			items cm.List[witdecorations.Decoration],
		) outcome {
			s.sets = append(s.sets, shown{target: target, surface: surfaceName, items: items.Slice()})
			return s.settle()
		},
		Clear: func(
			target witdecorations.Target,
			surfaceName string,
		) outcome {
			s.clears = append(s.clears, shown{target: target, surface: surfaceName})
			return s.settle()
		},
	}
}

func (s *screen) settle() outcome {
	if s.failure != nil {
		return cm.Err[outcome](*s.failure)
	}
	return cm.OK[outcome](struct{}{})
}

type shown struct {
	target  witdecorations.Target
	surface string
	items   []witdecorations.Decoration
}

type outcome = cm.Result[witdecorations.Error, struct{}, witdecorations.Error]

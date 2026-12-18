package ignore_test

import (
	"reflect"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	hostfolder "github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/listing"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/ignore"
)

var (
	_ wire.Index  = (*hostfolder.Port)(nil)
	_ wire.Pusher = (*hostfolder.Port)(nil)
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
		Git:         &git{},
		Decorations: (&screen{}).imports(),
	})
	checkout := listing.Checkout{Key: "repo:/r", Root: "/r", Kind: listing.KindRepo, BadgeKey: "repo:/r"}
	if err := ignore.New(deps).Sync("space", checkout); err == nil {
		t.Fatal("sync of a checkout whose directory is missing succeeded")
	}
	deps.Files = wire.NewFiles(disk{})
	if err := ignore.New(deps).Sync("space", checkout); err != nil {
		t.Fatalf("sync: %v", err)
	}
	want := []patternPush{{space: "space", key: "repo:/r", patterns: []string{"!/.git/", "!/.git/**"}}}
	if !reflect.DeepEqual(source.pushed, want) {
		t.Fatalf("pushed = %+v, want %+v", source.pushed, want)
	}
}

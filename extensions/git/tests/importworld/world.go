package importworld

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
)

const (
	DevelopPath = "/home/u/.crowbar/spaces/space-1/git/develop.1"
	DevelopKey  = RepoKey + "/wt:" + DevelopPath
)

type World struct {
	Boom           error
	Spaces         []locale.Space
	folders        map[string]map[string]store.Entry
	issued         int
	Threads        []string
	Tops           map[string]string
	Verified       map[string]bool
	Head           string
	Local          map[string]bool
	Tracking       map[string]bool
	Holders        map[string]checkout.Holder
	CheckedOut     []string
	Protected      []string
	Owner          []byte
	OwnerErr       error
	Files          map[string][]byte
	StatErr        error
	Stored         [][]byte
	PutErr         error
	Offered        []string
	Locks          []site.Folder
	Reconciled     []string
	ReconciledKeys []string
	RefreshedKeys  []string
	Warnings       []string
	allocated      []string
	AddErr         error
	ThreadErr      error
	ListErr        error
	ThreadListErr  error
	TopErr         error
	BarePath       string
}

func NewWorld() *World {
	return &World{
		Boom:     errors.New("boom"),
		Spaces:   []locale.Space{{ID: Space, Name: "Main", Root: SpaceRoot}},
		folders:  map[string]map[string]store.Entry{},
		Tops:     map[string]string{RepoPath: RepoPath},
		Verified: map[string]bool{},
		Local:    map[string]bool{},
		Tracking: map[string]bool{},
		Holders:  map[string]checkout.Holder{},
		Files:    map[string][]byte{},
	}
}

func (w *World) SpaceSource() locale.Spaces {
	return spaceView{world: w}
}

func (w *World) Lookup() setup.Lookup {
	return setup.NewLookup(w)
}

func (w *World) Service() repoimport.Service {
	return repoimport.New(w.deps())
}

func (w *World) deps() setup.Deps {
	return setup.Deps{
		Spaces:     spaceView{world: w},
		Listing:    w,
		Upserts:    w,
		Allocator:  w,
		Icons:      w,
		Threads:    w.ThreadSource(),
		Repos:      w,
		Branches:   w,
		Checkouts:  w,
		Forge:      w,
		Avatars:    w,
		Files:      w,
		Locks:      w,
		Rows:       w,
		Reconciler: w,
		Logger:     w,
	}
}

package rig

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/adopt"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/swap"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	Space     = "space-1"
	spaceRoot = "/work"
	RepoPath  = "/work/app"
	RepoKey   = "repo:/work/app"
)

var ErrBoom = errors.New("boom")

type World struct {
	Spaces         []locale.Space
	folders        map[string]map[string]folder.Stored
	issued         int
	Threads        []string
	Tops           map[string]string
	Verified       map[string]bool
	Head           string
	Local          map[string]bool
	Tracking       map[string]bool
	Holders        map[string]worktree.Holder
	CheckedOut     []string
	Protected      []string
	Owner          []byte
	OwnerErr       error
	Files          map[string][]byte
	StatErr        error
	Stored         [][]byte
	PutErr         error
	Locks          []site.Folder
	Reconciled     []string
	ReconciledKeys []string
	Warnings       []string
	allocated      []string
	AddErr         error
	ThreadErr      error
	ListErr        error
	ThreadListErr  error
	TopErr         error
}

func NewWorld() *World {
	return &World{
		Spaces:   []locale.Space{{ID: Space, Name: "Main", Root: spaceRoot}},
		folders:  map[string]map[string]folder.Stored{},
		Tops:     map[string]string{RepoPath: RepoPath},
		Verified: map[string]bool{},
		Local:    map[string]bool{},
		Tracking: map[string]bool{},
		Holders:  map[string]worktree.Holder{},
		Files:    map[string][]byte{},
	}
}

func (w *World) Service() *repoimport.Service {
	return repoimport.New(w.deps())
}

func (w *World) Adder() adopt.Adder {
	session := setup.NewSession(w.deps())
	creator := mint.New(session)
	return adopt.New(session, creator, stamp.New(session, creator), guard.New(session, creator))
}

func (w *World) Renamer() rename.Renamer {
	session := setup.NewSession(w.deps())
	return rename.New(locate.New(session), mint.New(session))
}

func (w *World) IconChanger() swap.IconChanger {
	session := setup.NewSession(w.deps())
	return swap.New(session, locate.New(session), mint.New(session))
}

func (w *World) deps() setup.Deps {
	return setup.Deps{
		Spaces:     spaceView{world: w},
		Listing:    w,
		Upserts:    w,
		Allocator:  w,
		Icons:      w,
		Threads:    threadView{world: w},
		Repos:      w,
		Branches:   w,
		Checkouts:  w,
		Forge:      w,
		Avatars:    w,
		Files:      w,
		Locks:      w,
		Reconciler: w,
		Logger:     w,
	}
}

func (v spaceView) Get(id string) (
	found locale.Space,
	err error,
) {
	for _, candidate := range v.world.Spaces {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return locale.Space{}, fmt.Errorf("no space %s", id)
}

func (w *World) Get(key string) (stored folder.Stored) {
	return w.folders[Space][key]
}

func (w *World) Keys() (keys []string) {
	for key := range w.folders[Space] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func (w *World) Repo(
	t Failer,
	name string,
) {
	t.Helper()
	if _, err := w.Adder().Add(locale.Request{Space: Space, Path: RepoPath, Name: name}); err != nil {
		t.Fatalf("add: %v", err)
	}
}

func (w *World) Add(path string) (
	key string,
	err error,
) {
	return w.Adder().Add(locale.Request{Space: Space, Path: path})
}

func (w *World) Invoke(
	t Failer,
	id string,
	call invocation.Call,
	values string,
) error {
	t.Helper()
	route, found := w.Service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	call.SpaceID = Space
	_, err := route(call, values)
	return err
}

const (
	DevelopPath = "/home/u/.crowbar/spaces/space-1/git/develop.1"
	DevelopKey  = RepoKey + "/wt:" + DevelopPath
)

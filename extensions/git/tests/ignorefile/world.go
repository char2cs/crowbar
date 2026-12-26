package ignorefile

import (
	"github.com/char2cs/crowbar/extensions/git/internal/ignore"
	"github.com/char2cs/crowbar/extensions/git/internal/ignore/badge"
	push "github.com/char2cs/crowbar/extensions/git/internal/ignore/push"
)

type World struct {
	Files       map[string]string
	Listing     string
	Discoveries [][]string
	ListErr     error
	PushErr     error
	BadgeErr    error
	Submodules  string
	ReadErr     error
	FileErr     error
	GitPath     string
	Patterns    map[string][]string
	Pushes      int
	Badges      map[string]badge.Badge
	ListCalls   [][]string
}

func New() *World {
	return &World{
		Files:    map[string]string{},
		Patterns: map[string][]string{},
		Badges:   map[string]badge.Badge{},
	}
}

func (w *World) Syncer() ignore.Syncer {
	return ignore.New(push.Deps{Files: w, Runner: w, Patterns: w, Badges: w})
}

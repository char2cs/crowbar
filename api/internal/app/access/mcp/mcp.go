package mcp

import (
	"github.com/char2cs/crowbar/api/internal/app/repository/folder"
)

func New(
	engine DispatchEngine,
	runners DispatchRunners,
	folders folder.Reader,
	spaces DispatchSpaces,
	servers DispatchServers,
	core DispatchCore,
	directory ExtcallDirectory,
	extensions ExtcallExtensions,
	identifiers DispatchIdentifiers,
	bus StreamBus,
) *Dispatch {
	return &Dispatch{
		engine:      engine,
		runners:     runners,
		folders:     folders,
		spaces:      spaces,
		servers:     servers,
		core:        core,
		directory:   directory,
		extensions:  extensions,
		identifiers: identifiers,
		bus:         bus,
		streams:     &streamRegistry{open: map[string]map[chan []byte]struct{}{}},
	}
}

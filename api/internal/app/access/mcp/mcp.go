package mcp

import "github.com/char2cs/crowbar/api/internal/app/repository/folder"

func New(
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

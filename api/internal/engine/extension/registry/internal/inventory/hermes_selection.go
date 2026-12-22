package inventory

import (
	"cmp"
	"slices"

	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

const reservedCoreServers = 1

func selectHermes(
	servers []domaintool.Server,
) {
	var waiting []*domaintool.Server
	for index := range servers {
		if eligible(servers[index]) {
			waiting = append(waiting, &servers[index])
		}
	}
	slices.SortFunc(waiting, bundledThenByID)
	for _, server := range waiting[:min(len(waiting), ceiling.MaxHermesServers-reservedCoreServers)] {
		server.Hermes = true
	}
}

func eligible(
	server domaintool.Server,
) bool {
	return server.Enabled && server.Granted && len(server.Tools) > 0
}

func bundledThenByID(
	left *domaintool.Server,
	right *domaintool.Server,
) int {
	bundled := record.ReservedID.String()
	switch {
	case left.ID == bundled:
		return -1
	case right.ID == bundled:
		return 1
	}
	return cmp.Compare(left.ID, right.ID)
}

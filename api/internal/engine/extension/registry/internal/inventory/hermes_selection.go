package inventory

import (
	domaintool "github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

const reservedCoreServers = 1

func selectHermes(
	servers []domaintool.Server,
) {
	free := ceiling.MaxHermesServers - reservedCoreServers
	for index := range servers {
		if free == 0 {
			return
		}
		if eligible(servers[index]) {
			servers[index].Hermes = true
			free--
		}
	}
}

func eligible(
	server domaintool.Server,
) bool {
	return server.Enabled && server.Granted && len(server.Tools) > 0
}

package endpoint

import "github.com/char2cs/crowbar/api/internal/domain/tool"

const hermesProvider = "hermes"

func Listed(
	providerID string,
	server tool.Server,
) bool {
	return providerID != hermesProvider || server.Hermes
}

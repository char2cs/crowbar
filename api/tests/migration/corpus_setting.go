package migration

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/agent"
)

func addSettings(
	b *corpusBuilder,
) {
	for priority, provider := range []string{"claude", "codex", "hermes"} {
		b.world.preferences = append(b.world.preferences, agent.ProviderPreference{
			ProviderID:  provider,
			Priority:    priority,
			Disabled:    provider == "codex",
			MCPDisabled: provider == "hermes",
		})
	}
	addClients(b)
	if len(b.world.chats) == 0 {
		return
	}
	first := b.world.chats[0]
	b.world.telemetry = append(b.world.telemetry, agent.ChatTelemetry{
		ChatID:     first.ID,
		ReportJSON: fmt.Sprintf(`{"chatId":%q,"turns":1}`, first.ID),
		ObservedAt: b.clock(),
	})
}

func addClients(
	b *corpusBuilder,
) {
	revoked := b.clock()
	b.world.clients = append(b.world.clients,
		legacy.Client{
			ID:        b.id("client"),
			TokenHash: b.id("token"),
			Name:      "phone",
			PairedAt:  b.clock(),
			LastSeen:  b.clock(),
		},
		legacy.Client{
			ID:        b.id("client"),
			TokenHash: b.id("token"),
			Name:      "old laptop",
			PairedAt:  b.clock(),
			LastSeen:  b.clock(),
			RevokedAt: &revoked,
		},
	)
}

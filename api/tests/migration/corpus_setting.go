package migration

import (
	"fmt"
)

func (b *corpusBuilder) addSettings() {
	for priority, provider := range []string{"claude", "codex", "hermes"} {
		b.world.preferences = append(b.world.preferences, legacyAgentProviderPreference{
			ProviderID:  provider,
			Priority:    priority,
			Disabled:    provider == "codex",
			MCPDisabled: provider == "hermes",
		})
	}
	b.addClients()
	if len(b.world.chats) == 0 {
		return
	}
	first := b.world.chats[0]
	b.world.telemetry = append(b.world.telemetry, legacyAgentChatTelemetry{
		ChatID:     first.ID,
		ReportJSON: fmt.Sprintf(`{"chatId":%q,"turns":1}`, first.ID),
		ObservedAt: b.clock(),
	})
}

func (b *corpusBuilder) addClients() {
	revoked := b.clock()
	b.world.clients = append(b.world.clients,
		legacyClient{
			ID:        b.id("client"),
			TokenHash: b.id("token"),
			Name:      "phone",
			PairedAt:  b.clock(),
			LastSeen:  b.clock(),
		},
		legacyClient{
			ID:        b.id("client"),
			TokenHash: b.id("token"),
			Name:      "old laptop",
			PairedAt:  b.clock(),
			LastSeen:  b.clock(),
			RevokedAt: &revoked,
		},
	)
}

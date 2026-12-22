package corpus

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/agent"
)

func addSettings(
	b *draft.Builder,
) {
	for priority, provider := range []string{"claude", "codex", "hermes"} {
		b.World.Preferences = append(b.World.Preferences, agent.ProviderPreference{
			ProviderID:  provider,
			Priority:    priority,
			Disabled:    provider == "codex",
			MCPDisabled: provider == "hermes",
		})
	}
	addClients(b)
	if len(b.World.Chats) == 0 {
		return
	}
	first := b.World.Chats[0]
	b.World.Telemetry = append(b.World.Telemetry, agent.ChatTelemetry{
		ChatID:     first.ID,
		ReportJSON: fmt.Sprintf(`{"chatId":%q,"turns":1}`, first.ID),
		ObservedAt: b.Clock(),
	})
}

func addClients(
	b *draft.Builder,
) {
	revoked := b.Clock()
	b.World.Clients = append(b.World.Clients,
		legacy.Client{
			ID:        b.ID("client"),
			TokenHash: b.ID("token"),
			Name:      "phone",
			PairedAt:  b.Clock(),
			LastSeen:  b.Clock(),
		},
		legacy.Client{
			ID:        b.ID("client"),
			TokenHash: b.ID("token"),
			Name:      "old laptop",
			PairedAt:  b.Clock(),
			LastSeen:  b.Clock(),
			RevokedAt: &revoked,
		},
	)
}

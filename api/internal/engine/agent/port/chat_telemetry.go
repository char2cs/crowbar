package port

import "github.com/char2cs/crowbar/api/internal/domain"

type ChatTelemetry interface {
	Store[domain.AgentChatTelemetry, string]
	StoreLister[domain.AgentChatTelemetry, string]
}

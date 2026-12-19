package port

import (
	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type ChatTelemetry interface {
	Store[agent.ChatTelemetry, string]
	StoreLister[agent.ChatTelemetry, string]
}

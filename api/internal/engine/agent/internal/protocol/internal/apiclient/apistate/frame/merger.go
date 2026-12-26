package frame

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"

type Merger interface {
	Outbound(values map[string]string) (
		merged map[string]string,
		literals mapping.OutboundLiterals,
	)
	Inject(values map[string]string) (
		merged map[string]string,
		literals mapping.OutboundLiterals,
	)
	Literals() mapping.OutboundLiterals
}

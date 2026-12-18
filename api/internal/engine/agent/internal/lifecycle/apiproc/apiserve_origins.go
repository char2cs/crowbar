package apiproc

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ApiserveOrigins interface {
	Origin(
		threadID string,
		providerID string,
		relayID string,
	) protocol.ApidriverOrigin
}

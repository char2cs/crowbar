package session

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/canonical"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
)

type ResumeSessions interface {
	HandleSessionStart(
		ctx context.Context,
		runner model.Runner,
		event canonical.Event,
	) error

	Origin(
		threadID string,
		providerID string,
		relayID string,
	) protocol.ApidriverOrigin
}

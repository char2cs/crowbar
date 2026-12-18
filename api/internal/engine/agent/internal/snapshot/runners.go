package snapshot

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Runners interface {
	ByThread(
		threadID string,
	) (
		session.Runner,
		bool,
	)
}

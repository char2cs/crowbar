package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
)

type Runners interface {
	ByThread(
		threadID string,
	) (
		runner session.Runner,
		ok bool,
	)
	ByRunner(
		runnerID string,
	) (
		runner session.Runner,
		ok bool,
	)
	Unending(
		runnerID string,
	) (
		runner session.Runner,
		ok bool,
	)
}

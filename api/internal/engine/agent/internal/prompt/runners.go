package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type Runners interface {
	ByThread(
		threadID string,
	) (
		runner model.Runner,
		ok bool,
	)
	ByRunner(
		runnerID string,
	) (
		runner model.Runner,
		ok bool,
	)
	Unending(
		runnerID string,
	) (
		runner model.Runner,
		ok bool,
	)
}

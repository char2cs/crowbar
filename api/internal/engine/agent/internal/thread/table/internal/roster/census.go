package roster

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type Census interface {
	Settled(
		threadID string,
	) (
		runner model.Runner,
		ok bool,
	)
	Started() (
		started []model.Runner,
	)
	Unending(
		runnerID string,
	) (
		runner model.Runner,
		ok bool,
	)
}

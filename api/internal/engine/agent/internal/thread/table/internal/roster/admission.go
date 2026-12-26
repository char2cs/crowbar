package roster

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type Admission interface {
	Add(
		runner model.Runner,
	) error
	Update(
		runnerID string,
		change func(*model.Runner),
	) (
		runner model.Runner,
		ok bool,
	)
	Remove(
		runnerID string,
	)
}

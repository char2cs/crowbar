package roster

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

type Finder interface {
	View(
		threadID string,
	) (
		view View,
		ok bool,
	)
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
}

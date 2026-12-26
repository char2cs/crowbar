package termwait

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait/internal/frame"

type Watcher struct {
	Waits
	Loop
}

func NewWatcher(
	deps Deps,
) Watcher {
	watched := &watching{deps: deps, state: map[string]frame.State{}, wake: make(chan struct{}, 1)}
	return Watcher{Waits: watched, Loop: watched}
}

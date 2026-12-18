package stub

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"

type Runners map[string]string

func (r Runners) ByRunner(
	runnerID string,
) (
	runner session.Runner,
	ok bool,
) {
	threadID, ok := r[runnerID]
	return session.Runner{ID: runnerID, CurrentChatID: threadID}, ok
}

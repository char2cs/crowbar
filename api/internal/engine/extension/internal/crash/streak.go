package crash

import "github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"

type streak struct {
	failures int
	reason   string
}

func (s *streak) fail(
	reason string,
) (
	broke bool,
) {
	s.failures++
	s.reason = reason
	return s.failures == ceiling.FailuresInARow
}

func (s *streak) broken() bool {
	return s.failures >= ceiling.FailuresInARow
}

package presence

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/record"

type Running interface {
	Begin(
		threadID string,
	) (
		changed bool,
	)
	End(
		threadID string,
	) (
		changed bool,
	)
	Is(
		threadID string,
	) bool
}

func RequireIdle(
	running Running,
	threadIDs ...string,
) error {
	for _, id := range threadIDs {
		if running.Is(id) {
			return record.ErrBusy
		}
	}
	return nil
}

package pull

import (
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type Poller interface {
	Poll(
		space string,
		all []row.Folder,
		target row.Folder,
	) error
	PollForge(space string) error
	SweepPulls(space string) error
}

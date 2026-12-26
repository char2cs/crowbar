package lock

import (
	"github.com/char2cs/crowbar/extensions/git/internal/rowaction"
)

type Actions interface {
	Set(
		folder string,
		items []rowaction.State,
	) error
}

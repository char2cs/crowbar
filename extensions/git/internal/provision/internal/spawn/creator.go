package spawn

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/retry"
)

type Creator struct {
	*retry.Retrier
}

package migrate

import (
	"github.com/char2cs/crowbar/api/internal/core/home"
)

type History struct {
	home home.Home
	view ledgerView
}

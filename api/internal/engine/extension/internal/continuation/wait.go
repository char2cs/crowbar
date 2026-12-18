package continuation

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type wait struct {
	owner     domain.ExtensionID
	topic     string
	onTimeout []byte
	deadline  time.Time
	done      chan struct{}
	settled   bool
	result    outcome
}

type outcome struct {
	value []byte
	err   error
}

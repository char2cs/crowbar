package desk

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"
)

type slot struct {
	prompt    answer.Prompt
	done      chan struct{}
	stdout    []byte
	once      sync.Once
	decidedAt time.Time
	spent     bool
	answering *claim
	displaced *slot
}

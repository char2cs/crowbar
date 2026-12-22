package desk

import (
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port"
)

type slot struct {
	prompt    port.AnswerPrompt
	done      chan struct{}
	stdout    []byte
	once      sync.Once
	decidedAt time.Time
	spent     bool
	answering *claim
	displaced *slot
}

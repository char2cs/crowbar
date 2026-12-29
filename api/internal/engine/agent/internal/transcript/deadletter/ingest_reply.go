package deadletter

import "github.com/char2cs/crowbar/api/internal/engine/agent/port/answer"

type IngestReply struct {
	Body []byte
	Held answer.Waiter
}

package migration

import (
	"time"
)

type chatledgerChatKey struct {
	oldest  time.Time
	undated bool
}

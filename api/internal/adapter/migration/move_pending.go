package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type movePending struct {
	thread thread.ID
	move   moveLegacy
}

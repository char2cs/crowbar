package migration

import "github.com/char2cs/crowbar/api/internal/domain"

type movePending struct {
	thread domain.ThreadID
	move   moveLegacy
}

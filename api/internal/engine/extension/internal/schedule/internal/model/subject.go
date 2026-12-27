package model

import "github.com/char2cs/crowbar/api/internal/domain/thread"

type Subject struct {
	SpaceID  string
	ThreadID thread.ID
}

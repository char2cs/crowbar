package folder

import "github.com/char2cs/crowbar/api/internal/domain"

type Working interface {
	IsWorking(thread domain.ThreadID) bool
}

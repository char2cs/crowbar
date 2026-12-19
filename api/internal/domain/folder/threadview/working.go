package threadview

import (
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Working interface {
	IsWorking(thread thread.ID) bool
}

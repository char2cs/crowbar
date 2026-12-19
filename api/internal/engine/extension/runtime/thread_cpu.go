package runtime

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/internal/wacogo"
)

type ThreadCPU = wacogo.ThreadCPU

func NewThreadCPU() (
	cpu ThreadCPU,
	err error,
) {
	return wacogo.NewThreadCPU()
}

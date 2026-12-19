package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type termwaitChange struct {
	threadID string
	wait     terminal.Wait
}

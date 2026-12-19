package prompt

import (
	"github.com/char2cs/crowbar/api/internal/domain/terminal"
)

type termwaitState struct {
	screen    termwaitScreenCache
	published terminal.Wait
}

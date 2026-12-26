package termanswer

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

type Waits interface {
	Wait(
		threadID string,
	) terminal.Wait
}

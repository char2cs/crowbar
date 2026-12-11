package log

import "github.com/char2cs/crowbar/api/internal/engine/bus/port"

type Log struct {
	facts     Facts
	retention Retention
	spaces    port.Spaces
}

func New(
	facts Facts,
	retention Retention,
	spaces port.Spaces,
) *Log {
	return &Log{facts: facts, retention: retention, spaces: spaces}
}

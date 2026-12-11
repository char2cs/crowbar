package log

import "github.com/char2cs/crowbar/api/internal/engine/bus/port"

type Query struct {
	Source string
	After  int64
	Limit  int
	Filter func(port.Fact) bool
}

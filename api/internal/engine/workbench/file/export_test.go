package file

import "github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"

func (e *Engine) Claims() *pathlock.Table {
	return e.writes
}

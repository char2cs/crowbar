package subject

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

type Class int

const (
	ClassRow Class = iota
	ClassFile
)

func (c Class) Room(
	used int,
) int {
	if c == ClassFile {
		return ceiling.MaxDecorationsPerFileKind - used
	}
	return ceiling.MaxDecorationsPerKind - used
}

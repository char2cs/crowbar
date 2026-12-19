package decoration

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type Class int

const (
	ClassRow Class = iota
	ClassFile
)

func (c Class) room(
	used int,
) int {
	if c == ClassFile {
		return model.MaxDecorationsPerFileKind - used
	}
	return model.MaxDecorationsPerKind - used
}

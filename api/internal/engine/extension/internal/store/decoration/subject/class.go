package subject

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/quota"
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
		return quota.MaxDecorationsPerFileKind - used
	}
	return quota.MaxDecorationsPerKind - used
}

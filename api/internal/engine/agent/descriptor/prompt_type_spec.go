package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type PromptTypeSpec = spec.PromptTypeSpec

const (
	InputPaste       = spec.InputPaste
	DuringTurn       = spec.DuringTurn
	DuringCompaction = spec.DuringCompaction
)

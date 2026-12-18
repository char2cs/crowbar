package rig

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type UnitResult = cm.Result[types.Error, struct{}, types.Error]

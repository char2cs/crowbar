package rig

import (
	"go.bytecodealliance.org/cm"

	witoperations "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/operations"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
)

type StartResult = cm.Result[witoperations.ErrorShape, witoperations.Operation, types.Error]

package model

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
)

type Func struct {
	Name     string
	Kind     kind.Func
	Params   []Named
	Result   *Type
	Resource *Type
}

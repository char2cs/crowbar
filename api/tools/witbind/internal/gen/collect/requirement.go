package collect

import "github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"

type Requirement struct {
	Type *model.Type
	Dir  Direction
}

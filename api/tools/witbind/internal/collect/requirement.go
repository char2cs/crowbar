package collect

import "github.com/char2cs/crowbar/api/tools/witbind/internal/model"

type Requirement struct {
	Type *model.Type
	Dir  Direction
}

package function

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const (
	genMethodWire      = "[method]%s.%s"
	genStaticWire      = "[static]%s.%s"
	genConstructorWire = "[constructor]%s"
)

type Func struct {
	Func     *model.Func
	Wire     string
	Resource *model.Type
	Go       string
}

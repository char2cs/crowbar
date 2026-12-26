package codec

import "github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"

type Router interface {
	Lift(owner *model.Interface) string
	Lower(owner *model.Interface) string
}

package ancestry

import "github.com/char2cs/crowbar/extensions/guest/invocation"

type BaseRefs interface {
	Base(call invocation.Call) (ref string, err error)
}

package handle

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func StateType(iface *model.Interface) string {
	return typing.Local(iface.Name) + "State"
}

func ResourceField(resource *model.Type) string {
	return typing.Local(resource.Name) + "TR"
}

func Emit(
	w *writer.Writer,
	e *collect.Entry,
) {
	resource := e.Type.Elem
	if e.Type.Kind == kind.Own && e.Lower {
		w.Emitf(genOwnHelper, e.Key, e.Go, StateType(resource.Interface), ResourceField(resource))
	}
	if e.Type.Kind == kind.Borrow && e.Lift {
		w.Raw(fmt.Sprintf(genBorrowHelper, e.Key, e.Go))
	}
}

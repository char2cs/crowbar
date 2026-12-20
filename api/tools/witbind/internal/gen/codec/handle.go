package codec

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/gotype"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/write"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

func StateType(iface *model.Interface) string {
	return gotype.Local(iface.Name) + "State"
}

func ResourceField(resource *model.Type) string {
	return gotype.Local(resource.Name) + "TR"
}

func genEmitHandle(
	w *write.Emitter,
	e *entry.Entry,
) {
	resource := e.Type.Elem
	if e.Type.Kind == kind.Own && e.Lower {
		w.Emitf(text.OwnHelper, e.Key, e.Go, StateType(resource.Interface), ResourceField(resource))
	}
	if e.Type.Kind == kind.Borrow && e.Lift {
		w.Raw(fmt.Sprintf(text.BorrowHelper, e.Key, e.Go))
	}
}

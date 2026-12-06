package witbind

import "fmt"

func genStateType(iface *WitInterface) string {
	return genLocal(iface.Name) + "State"
}

func genResourceField(resource *WitType) string {
	return genLocal(resource.Name) + "TR"
}

func genEmitHandle(
	w *genWriter,
	e *genEntry,
) {
	resource := e.Type.Elem
	if e.Type.Kind == WitKindOwn && e.Lower {
		w.emitf(genOwnHelper, e.Key, e.Go, genStateType(resource.Interface), genResourceField(resource))
	}
	if e.Type.Kind == WitKindBorrow && e.Lift {
		w.raw(fmt.Sprintf(genBorrowHelper, e.Key, e.Go))
	}
}

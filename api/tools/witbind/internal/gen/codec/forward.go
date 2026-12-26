package codec

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
)

const (
	genForwardLiftFlat  = "\treturn %s.LiftFlat%s(a, in)\n"
	genForwardLoadMem   = "\treturn %s.LoadMem%s(a, ptr)\n"
	genForwardLowerFlat = "\treturn %s.LowerFlat%s(a, out, v)\n"
	genForwardStoreMem  = "\treturn %s.StoreMem%s(a, ptr, v)\n"
)

func genEmitForward(
	w *writer.Writer,
	e *collect.Entry,
	router Router,
) {
	if e.Lift {
		lift := router.Lift(e.Type.Interface)
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genForwardLiftFlat, lift, e.Key))
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genForwardLoadMem, lift, e.Key))
	}
	if e.Lower {
		lower := router.Lower(e.Type.Interface)
		w.Function(writer.SigLowerFlat, e, fmt.Sprintf(genForwardLowerFlat, lower, e.Key))
		w.Function(writer.SigStoreMem, e, fmt.Sprintf(genForwardStoreMem, lower, e.Key))
	}
}

package codec

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/typing"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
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
) {
	owner := typing.GoPackage(e.Type.Interface.Name)
	if e.Lift {
		w.Function(writer.SigLiftFlat, e, fmt.Sprintf(genForwardLiftFlat, owner, e.Key))
		w.Function(writer.SigLoadMem, e, fmt.Sprintf(genForwardLoadMem, owner, e.Key))
	}
	if e.Lower {
		w.Function(writer.SigLowerFlat, e, fmt.Sprintf(genForwardLowerFlat, owner, e.Key))
		w.Function(writer.SigStoreMem, e, fmt.Sprintf(genForwardStoreMem, owner, e.Key))
	}
}

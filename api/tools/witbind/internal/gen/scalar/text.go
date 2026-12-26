package scalar

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/writer"
)

const (
	genPrimLiftFlat  = "\treturn %s, nil\n"
	genPrimLoadMem   = "\traw, err := a.Read%d(ptr)\n" + writer.CheckV + "\treturn %s, nil\n"
	genPrimLowerFlat = "\tout.Put(%s)\n\treturn nil\n"
	genPrimStoreMem  = "\treturn a.Write%d(ptr, uint%d(%s))\n"
)

const (
	genEnumLiftFlat = "\traw := uint32(in.Next())\n\tif raw >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	genEnumLoadMem  = "\traw, err := a.Read%d(ptr)\n" + writer.CheckV + "\tif uint64(raw) >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	genFlagsLift    = "\treturn %s(in.Next()), nil\n"
	genFlagsLoad    = "\traw, err := a.Read%d(ptr)\n" + writer.CheckV + "\treturn %s(raw), nil\n"
	genScalarLower  = "\tout.Put(uint64(v))\n\treturn nil\n"
	genScalarStore  = "\treturn a.Write%d(ptr, uint%d(v))\n"
)

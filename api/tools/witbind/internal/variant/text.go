package variant

import (
	"github.com/char2cs/crowbar/api/tools/witbind/internal/writer"
)

const (
	genVariantLiftFlat = "\tstart := in.Position()\n\tdisc := uint32(in.Next())\n\tswitch disc {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", disc)\n\t}\n\tin.Seek(start + %d)\n\treturn v, nil\n"
	genVariantLoadMem  = "\traw, err := a.Read%d(ptr)\n" + writer.CheckV + "\tswitch uint64(raw) {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn v, nil\n"
	genVariantLower    = "\tswitch %s {\n%s%s\t}\n\treturn nil\n"
	genVariantFallback = "\tdefault:\n\t\treturn fmt.Errorf(\"%s: unknown case %%T\", v)\n"
	genSwitchWithValue = "v.(type)"
	genSwitchBound     = "c := v.(type)"
	genSwitchPlain     = ""
)

const (
	genBranchLiftPayloadFlat = "\tcase %d:\n\t\tp, err := LiftFlat%s(a, in)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	genBranchLiftPayloadMem  = "\tcase %d:\n\t\tp, err := LoadMem%s(a, ptr+%d)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	genBranchLiftBare        = "\tcase %d:\n\t\t%s\n"
	genBranchLowerHead       = "\t%s\n"
	genBranchLowerDiscFlat   = "\t\tout.Put(%d)\n"
	genBranchLowerDiscMem    = "\t\tif err = a.Write%d(ptr, uint%d(%d)); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPayFlat    = "\t\tif err = LowerFlat%s(a, out, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPayMem     = "\t\tif err = StoreMem%s(a, ptr+%d, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPad        = "\t\tout.Pad(%d)\n"
)

package writer

const (
	SigLiftFlat  = "func LiftFlat%[1]s(a *%[3]sCtx, in *%[3]sIn) (v %[2]s, err error) {\n"
	SigLoadMem   = "func LoadMem%[1]s(a *%[3]sCtx, ptr uint32) (v %[2]s, err error) {\n"
	SigLowerFlat = "func LowerFlat%[1]s(a *%[3]sCtx, out *%[3]sOut, v %[2]s) (err error) {\n"
	SigStoreMem  = "func StoreMem%[1]s(a *%[3]sCtx, ptr uint32, v %[2]s) (err error) {\n"
	genFuncEnd   = "}\n\n"
	CheckV       = "\tif err != nil {\n\t\treturn v, err\n\t}\n"
	CheckErr     = "\tif err != nil {\n\t\treturn err\n\t}\n"
)

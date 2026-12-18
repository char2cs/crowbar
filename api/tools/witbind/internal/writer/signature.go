package writer

const (
	SigLiftFlat  = "func LiftFlat%s(a *abi.Ctx, in *abi.In) (v %s, err error) {\n"
	SigLoadMem   = "func LoadMem%s(a *abi.Ctx, ptr uint32) (v %s, err error) {\n"
	SigLowerFlat = "func LowerFlat%s(a *abi.Ctx, out *abi.Out, v %s) (err error) {\n"
	SigStoreMem  = "func StoreMem%s(a *abi.Ctx, ptr uint32, v %s) (err error) {\n"
	genFuncEnd   = "}\n\n"
	CheckV       = "\tif err != nil {\n\t\treturn v, err\n\t}\n"
	CheckErr     = "\tif err != nil {\n\t\treturn err\n\t}\n"
)

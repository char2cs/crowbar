package record

const (
	genFieldLiftFlat  = "\tif v.%s, err = LiftFlat%s(a, in); err != nil {\n\t\treturn v, err\n\t}\n"
	genFieldLoadMem   = "\tif v.%s, err = LoadMem%s(a, ptr+%d); err != nil {\n\t\treturn v, err\n\t}\n"
	genFieldLowerFlat = "\tif err = LowerFlat%s(a, out, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	genFieldStoreMem  = "\tif err = StoreMem%s(a, ptr+%d, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	genTupleField     = "F%d"
	genReturnVNil     = "\treturn v, nil\n"
	genReturnNil      = "\treturn nil\n"
)

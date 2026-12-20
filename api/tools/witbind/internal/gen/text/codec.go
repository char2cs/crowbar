package text

const (
	SigLiftFlat  = "func liftFlat%s(a *abiCtx, in *flatIn) (v %s, err error) {\n"
	SigLoadMem   = "func loadMem%s(a *abiCtx, ptr uint32) (v %s, err error) {\n"
	SigLowerFlat = "func lowerFlat%s(a *abiCtx, out *flatOut, v %s) (err error) {\n"
	SigStoreMem  = "func storeMem%s(a *abiCtx, ptr uint32, v %s) (err error) {\n"
	FuncEnd      = "}\n\n"
	genCheckV    = "\tif err != nil {\n\t\treturn v, err\n\t}\n"
	genCheckErr  = "\tif err != nil {\n\t\treturn err\n\t}\n"
)

const (
	PrimLiftFlat  = "\treturn %s, nil\n"
	PrimLoadMem   = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\treturn %s, nil\n"
	PrimLowerFlat = "\tout.put(%s)\n\treturn nil\n"
	PrimStoreMem  = "\treturn a.write%d(ptr, uint%d(%s))\n"
)

const (
	EnumLiftFlat = "\traw := uint32(in.next())\n\tif raw >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	EnumLoadMem  = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\tif uint64(raw) >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	FlagsLift    = "\treturn %s(in.next()), nil\n"
	FlagsLoad    = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\treturn %s(raw), nil\n"
	ScalarLower  = "\tout.put(uint64(v))\n\treturn nil\n"
	ScalarStore  = "\treturn a.write%d(ptr, uint%d(v))\n"
)

const (
	SeqLiftFlat = "\tbase := uint32(in.next())\n\tcount := uint32(in.next())\n\treturn %s\n"
	SeqLoadMem  = "\tbase, err := a.read32(ptr)\n" + genCheckV +
		"\tcount, err := a.read32(ptr + 4)\n" + genCheckV + "\treturn %s\n"
	SeqLowerFlat = "\tbase, err := %s\n" + genCheckErr +
		"\tout.put(uint64(base))\n\tout.put(uint64(len(v)))\n\treturn nil\n"
	SeqStoreMem = "\tbase, err := %s\n" + genCheckErr +
		"\tif err = a.write32(ptr, base); err != nil {\n\t\treturn err\n\t}\n\treturn a.write32(ptr+4, uint32(len(v)))\n"
)

const ListRead = `func readList%[1]s(a *abiCtx, base uint32, count uint32) (v []%[2]s, err error) {
	if err = a.span(base, count, %[3]d); err != nil {
		return nil, err
	}
	v = make([]%[2]s, 0, count)
	for index := range count {
		item, err := loadMem%[4]s(a, base+index*%[3]d)
		if err != nil {
			return nil, err
		}
		v = append(v, item)
	}
	return v, nil
}

`

const ListWrite = `func writeList%[1]s(a *abiCtx, v []%[2]s) (base uint32, err error) {
	base, err = a.alloc(%[5]d, uint32(len(v))*%[3]d)
	if err != nil {
		return 0, err
	}
	for index, item := range v {
		if err = storeMem%[4]s(a, base+uint32(index)*%[3]d, item); err != nil {
			return 0, err
		}
	}
	return base, nil
}

`

const (
	FieldLiftFlat  = "\tif v.%s, err = liftFlat%s(a, in); err != nil {\n\t\treturn v, err\n\t}\n"
	FieldLoadMem   = "\tif v.%s, err = loadMem%s(a, ptr+%d); err != nil {\n\t\treturn v, err\n\t}\n"
	FieldLowerFlat = "\tif err = lowerFlat%s(a, out, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	FieldStoreMem  = "\tif err = storeMem%s(a, ptr+%d, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	TupleField     = "F%d"
	ReturnVNil     = "\treturn v, nil\n"
	ReturnNil      = "\treturn nil\n"
)

const (
	VariantLiftFlat = "\tstart := in.pos\n\tdisc := uint32(in.next())\n\tswitch disc {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", disc)\n\t}\n\tin.pos = start + %d\n\treturn v, nil\n"
	VariantLoadMem  = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\tswitch uint64(raw) {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn v, nil\n"
	VariantLower    = "\tswitch %s {\n%s%s\t}\n\treturn nil\n"
	VariantFallback = "\tdefault:\n\t\treturn fmt.Errorf(\"%s: unknown case %%T\", v)\n"
	SwitchWithValue = "v.(type)"
	SwitchBound     = "c := v.(type)"
	SwitchPlain     = ""
)

const (
	BranchLiftPayloadFlat = "\tcase %d:\n\t\tp, err := liftFlat%s(a, in)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	BranchLiftPayloadMem  = "\tcase %d:\n\t\tp, err := loadMem%s(a, ptr+%d)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	BranchLiftBare        = "\tcase %d:\n\t\t%s\n"
	BranchLowerHead       = "\t%s\n"
	BranchLowerDiscFlat   = "\t\tout.put(%d)\n"
	BranchLowerDiscMem    = "\t\tif err = a.write%d(ptr, uint%d(%d)); err != nil {\n\t\t\treturn err\n\t\t}\n"
	BranchLowerPayFlat    = "\t\tif err = lowerFlat%s(a, out, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	BranchLowerPayMem     = "\t\tif err = storeMem%s(a, ptr+%d, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	BranchLowerPad        = "\t\tout.pad(%d)\n"
)

const (
	OwnHelper = `func issue%[1]s(a *abiCtx, v %[2]s) (uint32, error) {
	if v == nil {
		return 0, errors.New("%[1]s: nil resource")
	}
	state := a.owner.UserState().(*%[3]s)
	rep := a.owner.RegisterResource(v)
	return a.cc.IssueOwnHandle(state.%[4]s, uint32(rep)).HandleID(), nil
}

func lowerFlat%[1]s(a *abiCtx, out *flatOut, v %[2]s) (err error) {
	handle, err := issue%[1]s(a, v)
	if err != nil {
		return err
	}
	out.put(uint64(handle))
	return nil
}

func storeMem%[1]s(a *abiCtx, ptr uint32, v %[2]s) (err error) {
	handle, err := issue%[1]s(a, v)
	if err != nil {
		return err
	}
	return a.write32(ptr, handle)
}

`
	BorrowHelper = `func resolve%[1]s(a *abiCtx, rep uint32) (v %[2]s, err error) {
	object, err := a.borrow(rep)
	if err != nil {
		return v, err
	}
	v, ok := object.(%[2]s)
	if !ok {
		return v, fmt.Errorf("%[1]s: registered resource has another type")
	}
	return v, nil
}

func liftFlat%[1]s(a *abiCtx, in *flatIn) (v %[2]s, err error) {
	return resolve%[1]s(a, uint32(in.next()))
}

func loadMem%[1]s(a *abiCtx, ptr uint32) (v %[2]s, err error) {
	rep, err := a.read32(ptr)
	if err != nil {
		return v, err
	}
	return resolve%[1]s(a, rep)
}

`
)

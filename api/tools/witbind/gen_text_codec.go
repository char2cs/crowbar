package witbind

const (
	genSigLiftFlat  = "func liftFlat%s(a *abiCtx, in *flatIn) (v %s, err error) {\n"
	genSigLoadMem   = "func loadMem%s(a *abiCtx, ptr uint32) (v %s, err error) {\n"
	genSigLowerFlat = "func lowerFlat%s(a *abiCtx, out *flatOut, v %s) (err error) {\n"
	genSigStoreMem  = "func storeMem%s(a *abiCtx, ptr uint32, v %s) (err error) {\n"
	genFuncEnd      = "}\n\n"
	genCheckV       = "\tif err != nil {\n\t\treturn v, err\n\t}\n"
	genCheckErr     = "\tif err != nil {\n\t\treturn err\n\t}\n"
)

const (
	genPrimLiftFlat  = "\treturn %s, nil\n"
	genPrimLoadMem   = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\treturn %s, nil\n"
	genPrimLowerFlat = "\tout.put(%s)\n\treturn nil\n"
	genPrimStoreMem  = "\treturn a.write%d(ptr, uint%d(%s))\n"
)

const (
	genEnumLiftFlat = "\traw := uint32(in.next())\n\tif raw >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	genEnumLoadMem  = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\tif uint64(raw) >= %d {\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn %s(raw), nil\n"
	genFlagsLift    = "\treturn %s(in.next()), nil\n"
	genFlagsLoad    = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\treturn %s(raw), nil\n"
	genScalarLower  = "\tout.put(uint64(v))\n\treturn nil\n"
	genScalarStore  = "\treturn a.write%d(ptr, uint%d(v))\n"
)

const (
	genSeqLiftFlat = "\tbase := uint32(in.next())\n\tcount := uint32(in.next())\n\treturn %s\n"
	genSeqLoadMem  = "\tbase, err := a.read32(ptr)\n" + genCheckV +
		"\tcount, err := a.read32(ptr + 4)\n" + genCheckV + "\treturn %s\n"
	genSeqLowerFlat = "\tbase, err := %s\n" + genCheckErr +
		"\tout.put(uint64(base))\n\tout.put(uint64(len(v)))\n\treturn nil\n"
	genSeqStoreMem = "\tbase, err := %s\n" + genCheckErr +
		"\tif err = a.write32(ptr, base); err != nil {\n\t\treturn err\n\t}\n\treturn a.write32(ptr+4, uint32(len(v)))\n"
)

const genListRead = `func readList%[1]s(a *abiCtx, base uint32, count uint32) (v []%[2]s, err error) {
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

const genListWrite = `func writeList%[1]s(a *abiCtx, v []%[2]s) (base uint32, err error) {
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
	genFieldLiftFlat  = "\tif v.%s, err = liftFlat%s(a, in); err != nil {\n\t\treturn v, err\n\t}\n"
	genFieldLoadMem   = "\tif v.%s, err = loadMem%s(a, ptr+%d); err != nil {\n\t\treturn v, err\n\t}\n"
	genFieldLowerFlat = "\tif err = lowerFlat%s(a, out, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	genFieldStoreMem  = "\tif err = storeMem%s(a, ptr+%d, v.%s); err != nil {\n\t\treturn err\n\t}\n"
	genTupleField     = "F%d"
	genReturnVNil     = "\treturn v, nil\n"
	genReturnNil      = "\treturn nil\n"
)

const (
	genVariantLiftFlat = "\tstart := in.pos\n\tdisc := uint32(in.next())\n\tswitch disc {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", disc)\n\t}\n\tin.pos = start + %d\n\treturn v, nil\n"
	genVariantLoadMem  = "\traw, err := a.read%d(ptr)\n" + genCheckV + "\tswitch uint64(raw) {\n%s\tdefault:\n\t\treturn v, fmt.Errorf(\"%s: invalid case %%d\", raw)\n\t}\n\treturn v, nil\n"
	genVariantLower    = "\tswitch %s {\n%s%s\t}\n\treturn nil\n"
	genVariantFallback = "\tdefault:\n\t\treturn fmt.Errorf(\"%s: unknown case %%T\", v)\n"
	genSwitchWithValue = "v.(type)"
	genSwitchBound     = "c := v.(type)"
	genSwitchPlain     = ""
)

const (
	genBranchLiftPayloadFlat = "\tcase %d:\n\t\tp, err := liftFlat%s(a, in)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	genBranchLiftPayloadMem  = "\tcase %d:\n\t\tp, err := loadMem%s(a, ptr+%d)\n\t\tif err != nil {\n\t\t\treturn v, err\n\t\t}\n\t\t%s\n"
	genBranchLiftBare        = "\tcase %d:\n\t\t%s\n"
	genBranchLowerHead       = "\t%s\n"
	genBranchLowerDiscFlat   = "\t\tout.put(%d)\n"
	genBranchLowerDiscMem    = "\t\tif err = a.write%d(ptr, uint%d(%d)); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPayFlat    = "\t\tif err = lowerFlat%s(a, out, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPayMem     = "\t\tif err = storeMem%s(a, ptr+%d, %s); err != nil {\n\t\t\treturn err\n\t\t}\n"
	genBranchLowerPad        = "\t\tout.pad(%d)\n"
)

const (
	genOwnHelper = `func issue%[1]s(a *abiCtx, v %[2]s) (uint32, error) {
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
	genBorrowHelper = `func resolve%[1]s(a *abiCtx, rep uint32) (v %[2]s, err error) {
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

package handle

const (
	genOwnHelper = `func issue%[1]s(a *abi.Ctx, v %[2]s) (uint32, error) {
	if v == nil {
		return 0, errors.New("%[1]s: nil resource")
	}
	state := a.Owner().UserState().(*%[3]s)
	rep := a.Owner().RegisterResource(v)
	return a.Call().IssueOwnHandle(state.%[4]s, uint32(rep)).HandleID(), nil
}

func LowerFlat%[1]s(a *abi.Ctx, out *abi.Out, v %[2]s) (err error) {
	handle, err := issue%[1]s(a, v)
	if err != nil {
		return err
	}
	out.Put(uint64(handle))
	return nil
}

func StoreMem%[1]s(a *abi.Ctx, ptr uint32, v %[2]s) (err error) {
	handle, err := issue%[1]s(a, v)
	if err != nil {
		return err
	}
	return a.Write32(ptr, handle)
}

`
	genBorrowHelper = `func resolve%[1]s(a *abi.Ctx, rep uint32) (v %[2]s, err error) {
	object, err := a.Borrow(rep)
	if err != nil {
		return v, err
	}
	v, ok := object.(%[2]s)
	if !ok {
		return v, fmt.Errorf("%[1]s: registered resource has another type")
	}
	return v, nil
}

func LiftFlat%[1]s(a *abi.Ctx, in *abi.In) (v %[2]s, err error) {
	return resolve%[1]s(a, uint32(in.Next()))
}

func LoadMem%[1]s(a *abi.Ctx, ptr uint32) (v %[2]s, err error) {
	rep, err := a.Read32(ptr)
	if err != nil {
		return v, err
	}
	return resolve%[1]s(a, rep)
}

`
)

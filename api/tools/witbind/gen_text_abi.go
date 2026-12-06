package witbind

const genAbiSource = `var errMemory = errors.New("memory access out of range")

type Unit struct{}

type Result[O any, E any] struct {
	Ok     O
	Err    E
	Failed bool
}

type abiCtx struct {
	ctx   context.Context
	cc    *host.CallContext
	owner *host.ComponentInstance
}

type flatIn struct {
	stack []uint64
	pos   int
}

func (f *flatIn) next() uint64 {
	value := f.stack[f.pos]
	f.pos++
	return value
}

type flatOut struct {
	stack []uint64
	pos   int
}

func (f *flatOut) put(value uint64) {
	f.stack[f.pos] = value
	f.pos++
}

func (f *flatOut) pad(count int) {
	for range count {
		f.put(0)
	}
}

func boolBits(value bool) uint64 {
	if value {
		return 1
	}
	return 0
}

func (a *abiCtx) read8(ptr uint32) (uint8, error) {
	value, ok := a.cc.Memory().ReadByte(ptr)
	if !ok {
		return 0, errMemory
	}
	return value, nil
}

func (a *abiCtx) read16(ptr uint32) (uint16, error) {
	value, ok := a.cc.Memory().ReadUint16Le(ptr)
	if !ok {
		return 0, errMemory
	}
	return value, nil
}

func (a *abiCtx) read32(ptr uint32) (uint32, error) {
	value, ok := a.cc.Memory().ReadUint32Le(ptr)
	if !ok {
		return 0, errMemory
	}
	return value, nil
}

func (a *abiCtx) read64(ptr uint32) (uint64, error) {
	value, ok := a.cc.Memory().ReadUint64Le(ptr)
	if !ok {
		return 0, errMemory
	}
	return value, nil
}

func (a *abiCtx) write8(ptr uint32, value uint8) error {
	if !a.cc.Memory().WriteByte(ptr, value) {
		return errMemory
	}
	return nil
}

func (a *abiCtx) write16(ptr uint32, value uint16) error {
	if !a.cc.Memory().WriteUint16Le(ptr, value) {
		return errMemory
	}
	return nil
}

func (a *abiCtx) write32(ptr uint32, value uint32) error {
	if !a.cc.Memory().WriteUint32Le(ptr, value) {
		return errMemory
	}
	return nil
}

func (a *abiCtx) write64(ptr uint32, value uint64) error {
	if !a.cc.Memory().WriteUint64Le(ptr, value) {
		return errMemory
	}
	return nil
}

func (a *abiCtx) span(ptr uint32, count uint32, size uint32) error {
	bytes := uint64(count) * uint64(size)
	if uint64(ptr)+bytes > uint64(a.cc.Memory().Size()) {
		return errMemory
	}
	return a.cc.ChargeLift(bytes)
}

func (a *abiCtx) readBytes(ptr uint32, count uint32) ([]byte, error) {
	if err := a.span(ptr, count, 1); err != nil {
		return nil, err
	}
	view, ok := a.cc.Memory().Read(ptr, count)
	if !ok {
		return nil, errMemory
	}
	return append([]byte(nil), view...), nil
}

func (a *abiCtx) readString(ptr uint32, count uint32) (string, error) {
	data, err := a.readBytes(ptr, count)
	return string(data), err
}

func (a *abiCtx) alloc(align uint32, size uint32) (uint32, error) {
	if size == 0 {
		return align, nil
	}
	return a.cc.Realloc(a.ctx, 0, 0, align, size)
}

func (a *abiCtx) writeBytes(data []byte) (uint32, error) {
	ptr, err := a.alloc(1, uint32(len(data)))
	if err != nil {
		return 0, err
	}
	if len(data) > 0 && !a.cc.Memory().Write(ptr, data) {
		return 0, errMemory
	}
	return ptr, nil
}

func (a *abiCtx) writeString(value string) (uint32, error) {
	return a.writeBytes([]byte(value))
}

func (a *abiCtx) borrow(rep uint32) (any, error) {
	object, ok := a.owner.LookupResource(host.ExternHandle(rep))
	if !ok {
		return nil, fmt.Errorf("borrowed resource %d is not registered", rep)
	}
	return object, nil
}

func resourceDtor(ctx context.Context, _ *host.ComponentInstance, object any) error {
	dropper, ok := object.(interface{ Drop(context.Context) error })
	if !ok {
		return nil
	}
	return dropper.Drop(ctx)
}
`

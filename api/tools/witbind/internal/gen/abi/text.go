package abi

const genAbiSource = `var ErrMemory = errors.New("memory access out of range")

type Unit struct{}

type Result[O any, E any] struct {
	Ok     O
	Err    E
	Failed bool
}

type hostEntryKey struct{}

func OnHostCall(
	ctx context.Context,
	enter func() (leave func()),
) context.Context {
	return context.WithValue(ctx, hostEntryKey{}, enter)
}

func EnterHost(ctx context.Context) (leave func()) {
	enter, ok := ctx.Value(hostEntryKey{}).(func() func())
	if !ok {
		return func() {}
	}
	return enter()
}

func NewCtx(
	ctx context.Context,
	cc *host.CallContext,
	owner *host.ComponentInstance,
) *Ctx {
	return &Ctx{ctx: ctx, cc: cc, owner: owner}
}

func (a *Ctx) Owner() *host.ComponentInstance {
	return a.owner
}

func (a *Ctx) Call() *host.CallContext {
	return a.cc
}

type Ctx struct {
	ctx   context.Context
	cc    *host.CallContext
	owner *host.ComponentInstance
}

type In struct {
	stack []uint64
	pos   int
}

func NewIn(stack []uint64) *In {
	return &In{stack: stack}
}

func (f *In) Position() int {
	return f.pos
}

func (f *In) Seek(pos int) {
	f.pos = pos
}

func (f *In) Next() uint64 {
	value := f.stack[f.pos]
	f.pos++
	return value
}

type Out struct {
	stack []uint64
	pos   int
}

func NewOut(stack []uint64) *Out {
	return &Out{stack: stack}
}

func (f *Out) Put(value uint64) {
	f.stack[f.pos] = value
	f.pos++
}

func (f *Out) Pad(count int) {
	for range count {
		f.Put(0)
	}
}

func BoolBits(value bool) uint64 {
	if value {
		return 1
	}
	return 0
}

func (a *Ctx) Read8(ptr uint32) (uint8, error) {
	value, ok := a.cc.Memory().ReadByte(ptr)
	if !ok {
		return 0, ErrMemory
	}
	return value, nil
}

func (a *Ctx) Read16(ptr uint32) (uint16, error) {
	value, ok := a.cc.Memory().ReadUint16Le(ptr)
	if !ok {
		return 0, ErrMemory
	}
	return value, nil
}

func (a *Ctx) Read32(ptr uint32) (uint32, error) {
	value, ok := a.cc.Memory().ReadUint32Le(ptr)
	if !ok {
		return 0, ErrMemory
	}
	return value, nil
}

func (a *Ctx) Read64(ptr uint32) (uint64, error) {
	value, ok := a.cc.Memory().ReadUint64Le(ptr)
	if !ok {
		return 0, ErrMemory
	}
	return value, nil
}

func (a *Ctx) Write8(ptr uint32, value uint8) error {
	if !a.cc.Memory().WriteByte(ptr, value) {
		return ErrMemory
	}
	return nil
}

func (a *Ctx) Write16(ptr uint32, value uint16) error {
	if !a.cc.Memory().WriteUint16Le(ptr, value) {
		return ErrMemory
	}
	return nil
}

func (a *Ctx) Write32(ptr uint32, value uint32) error {
	if !a.cc.Memory().WriteUint32Le(ptr, value) {
		return ErrMemory
	}
	return nil
}

func (a *Ctx) Write64(ptr uint32, value uint64) error {
	if !a.cc.Memory().WriteUint64Le(ptr, value) {
		return ErrMemory
	}
	return nil
}

func (a *Ctx) Span(ptr uint32, count uint32, size uint32) error {
	bytes := uint64(count) * uint64(size)
	if uint64(ptr)+bytes > uint64(a.cc.Memory().Size()) {
		return ErrMemory
	}
	return a.cc.ChargeLift(bytes)
}

func (a *Ctx) ReadBytes(ptr uint32, count uint32) ([]byte, error) {
	if err := a.Span(ptr, count, 1); err != nil {
		return nil, err
	}
	view, ok := a.cc.Memory().Read(ptr, count)
	if !ok {
		return nil, ErrMemory
	}
	return append([]byte(nil), view...), nil
}

func (a *Ctx) ReadString(ptr uint32, count uint32) (string, error) {
	data, err := a.ReadBytes(ptr, count)
	return string(data), err
}

func (a *Ctx) Alloc(align uint32, size uint32) (uint32, error) {
	if size == 0 {
		return align, nil
	}
	return a.cc.Realloc(a.ctx, 0, 0, align, size)
}

func (a *Ctx) WriteBytes(data []byte) (uint32, error) {
	ptr, err := a.Alloc(1, uint32(len(data)))
	if err != nil {
		return 0, err
	}
	if len(data) > 0 && !a.cc.Memory().Write(ptr, data) {
		return 0, ErrMemory
	}
	return ptr, nil
}

func (a *Ctx) WriteString(value string) (uint32, error) {
	return a.WriteBytes([]byte(value))
}

func (a *Ctx) Borrow(rep uint32) (any, error) {
	object, ok := a.owner.LookupResource(host.ExternHandle(rep))
	if !ok {
		return nil, fmt.Errorf("borrowed resource %d is not registered", rep)
	}
	return object, nil
}

func ResourceDtor(ctx context.Context, _ *host.ComponentInstance, object any) error {
	defer EnterHost(ctx)()
	dropper, ok := object.(interface{ Drop(context.Context) error })
	if !ok {
		return nil
	}
	return dropper.Drop(ctx)
}
`

const (
	genTupleDecl     = "type Tuple%[1]d[%[2]s any] struct {\n%[3]s}\n\n"
	genTupleParam    = "T%d"
	genTupleMember   = "\tF%[1]d T%[1]d\n"
	genTupleParamSep = ", "
)

package binding

const (
	IDConst       = "const ID = %q\n\n"
	genImplDecl   = "type Host interface {\n%s}\n\n"
	genStateDecl  = "type %s struct {\n%s}\n\n"
	genStateImpl  = "\timpl Host\n"
	genStateRes   = "\t%s *wacogo.TypeResource\n"
	genBindingNew = `type Binding struct{ comp *host.Component }

func NewBinding(ctx context.Context, engine *wacogo.Engine) (*Binding, error) {
	builder := engine.NewHostBuilder(ID)
%[1]s	comp, err := builder.Build(ctx)
	if err != nil {
		return nil, fmt.Errorf("build %%s: %%w", ID, err)
	}
	return &Binding{comp: comp}, nil
}

func (b *Binding) Close(ctx context.Context) error {
	return b.comp.Close(ctx)
}

`
	genInstantiate = `func (b *Binding) Instantiate(ctx context.Context%[1]s) (*host.ComponentInstance, error) {
%[2]s	state := &%[3]s{%[4]s}
	inst, err := b.comp.Instantiate(ctx, host.WithUserState(state))
	if err != nil {
		return nil, fmt.Errorf("instantiate %%s: %%w", ID, err)
	}
%[5]s	return inst, nil
}

`
	genImplParam   = ", impl Host"
	genImplCheck   = "\tif impl == nil {\n\t\treturn nil, fmt.Errorf(\"instantiate %s: missing implementation\", ID)\n\t}\n"
	genImplInit    = "impl: impl"
	genResourceTR  = "\t%[1]s, ok := inst.Core().ExportedType(%[2]q).(*wacogo.TypeResource)\n\tif !ok {\n\t\t_ = inst.Close(ctx)\n\t\treturn nil, fmt.Errorf(\"%%s: resource %[2]s is not exported\", ID)\n\t}\n\tstate.%[1]s = %[1]s\n"
	genAddFunction = "\tbuilder.AddFunction(%q, &host.FuncType{\n\t\tParams: []host.Param{%s},\n\t\tResults: []host.ResultDecl{%s},\n\t}, %s)\n"
	genHostParam   = "{Name: %q, Type: %s}"
	genHostSelf    = "{Name: \"self\", Type: %s}"
	genHostResultD = "{Name: \"\", Type: %s}"
)

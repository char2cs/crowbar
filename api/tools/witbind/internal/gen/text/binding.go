package text

const (
	IDConst    = "const %sID = %q\n\n"
	ImplDecl   = "type %s interface {\n%s}\n\n"
	StateDecl  = "type %s struct {\n%s}\n\n"
	StateImpl  = "\timpl %s\n"
	StateRes   = "\t%s *wacogo.TypeResource\n"
	BindingNew = `type %[1]sBinding struct{ comp *host.Component }

func New%[1]sBinding(ctx context.Context, engine *wacogo.Engine) (*%[1]sBinding, error) {
	builder := engine.NewHostBuilder(%[1]sID)
%[2]s	comp, err := builder.Build(ctx)
	if err != nil {
		return nil, fmt.Errorf("build %%s: %%w", %[1]sID, err)
	}
	return &%[1]sBinding{comp: comp}, nil
}

func (b *%[1]sBinding) Close(ctx context.Context) error {
	return b.comp.Close(ctx)
}

`
	Instantiate = `func (b *%[1]sBinding) Instantiate(ctx context.Context%[2]s) (*host.ComponentInstance, error) {
%[3]s	state := &%[4]s{%[5]s}
	inst, err := b.comp.Instantiate(ctx, host.WithUserState(state))
	if err != nil {
		return nil, fmt.Errorf("instantiate %%s: %%w", %[1]sID, err)
	}
%[6]s	return inst, nil
}

`
	ImplParam   = ", impl %s"
	ImplCheck   = "\tif impl == nil {\n\t\treturn nil, fmt.Errorf(\"instantiate %%s: missing implementation\", %sID)\n\t}\n"
	ImplInit    = "impl: impl"
	ResourceTR  = "\t%[1]s, ok := inst.Core().ExportedType(%[2]q).(*wacogo.TypeResource)\n\tif !ok {\n\t\t_ = inst.Close(ctx)\n\t\treturn nil, fmt.Errorf(\"%%s: resource %[2]s is not exported\", %[3]sID)\n\t}\n\tstate.%[4]s = %[1]s\n"
	AddFunction = "\tbuilder.AddFunction(%q, &host.FuncType{\n\t\tParams: []host.Param{%s},\n\t\tResults: []host.ResultDecl{%s},\n\t}, %s)\n"
	HostParam   = "{Name: %q, Type: %s}"
	HostSelf    = "{Name: \"self\", Type: %s}"
	HostResultD = "{Name: \"\", Type: %s}"
)

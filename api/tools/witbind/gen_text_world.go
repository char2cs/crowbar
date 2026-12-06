package witbind

const (
	genWorldHead = `type Imports struct {
%[1]s}

type Bindings struct {
%[2]s}

func NewBindings(ctx context.Context, engine *wacogo.Engine) (*Bindings, error) {
	bindings := &Bindings{}
	var err error
%[3]s	return bindings, nil
}

func (b *Bindings) Close(ctx context.Context) error {
	var errs []error
%[4]s	return errors.Join(errs...)
}

func (b *Bindings) Link(ctx context.Context, imports Imports) (*Linked, error) {
	linked := &Linked{}
	var inst *host.ComponentInstance
	var err error
%[5]s	return linked, nil
}

type Linked struct {
	instances []*host.ComponentInstance
	options   []wacogo.InstantiateOption
}

func (l *Linked) add(name string, inst *host.ComponentInstance, cause error) error {
	if cause != nil {
		return cause
	}
	l.instances = append(l.instances, inst)
	l.options = append(l.options, wacogo.WithInstanceImport(name, inst.Core()))
	return nil
}

func (l *Linked) Options() []wacogo.InstantiateOption {
	return l.options
}

func (l *Linked) Caller() *host.ComponentInstance {
	if len(l.instances) == 0 {
		return nil
	}
	return l.instances[0]
}

func (l *Linked) Close(ctx context.Context) error {
	var errs []error
	for index := len(l.instances) - 1; index >= 0; index-- {
		errs = append(errs, l.instances[index].Close(ctx))
	}
	return errors.Join(errs...)
}
`
	genWorldImportField  = "\t%s %s\n"
	genWorldBindingField = "\t%s *%sBinding\n"
	genWorldCreate       = "\tif bindings.%[1]s, err = New%[2]sBinding(ctx, engine); err != nil {\n\t\t_ = bindings.Close(ctx)\n\t\treturn nil, err\n\t}\n"
	genWorldClose        = "\tif b.%[1]s != nil {\n\t\terrs = append(errs, b.%[1]s.Close(ctx))\n\t}\n"
	genWorldLink         = "\tinst, err = b.%[1]s.Instantiate(ctx%[3]s)\n\tif err = linked.add(%[2]sID, inst, err); err != nil {\n\t\t_ = linked.Close(ctx)\n\t\treturn nil, err\n\t}\n"
	genWorldImplArg      = ", imports.%s"
	genTupleDecl         = "type Tuple%[1]d[%[2]s any] struct {\n%[3]s}\n\n"
	genTupleParam        = "T%d"
	genTupleMember       = "\tF%[1]d T%[1]d\n"
	genTupleParamSep     = ", "
)

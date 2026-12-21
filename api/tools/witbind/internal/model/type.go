package model

type Type struct {
	Kind      Kind
	Name      string
	Interface *Interface
	Elem      *Type
	Ok        *Type
	Err       *Type
	Elems     []*Type
	Fields    []Field
	Cases     []Case
	Labels    []string
	Methods   []*Func
}

type Field struct {
	Name string
	Type *Type
}

type Case struct {
	Name    string
	Payload *Type
}

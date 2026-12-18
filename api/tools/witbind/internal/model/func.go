package model

type Func struct {
	Name     string
	Kind     FuncKind
	Params   []Param
	Result   *Type
	Resource *Type
}

package model

type Func struct {
	Name     string
	Kind     FuncKind
	Params   []Param
	Result   *Type
	Resource *Type
}

type Param struct {
	Name string
	Type *Type
}

type FuncKind int

const (
	FuncFree FuncKind = iota
	FuncMethod
	FuncStatic
	FuncConstructor
)

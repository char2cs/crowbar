package model

type Field struct {
	Name string
	Type *Type
}

type Param struct {
	Name string
	Type *Type
}

type Case struct {
	Name    string
	Payload *Type
}

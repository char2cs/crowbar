package model

type Interface struct {
	ID      string
	Name    string
	Package *Package
	Uses    []Use
	Types   []*Type
	Funcs   []*Func
}

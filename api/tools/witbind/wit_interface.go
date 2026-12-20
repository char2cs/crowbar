package main

type WitInterface struct {
	ID      string
	Name    string
	Package WitPackageID
	Uses    []WitUse
	Types   []*WitType
	Funcs   []*WitFunc
}

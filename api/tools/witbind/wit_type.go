package main

type WitType struct {
	Kind      WitKind
	Name      string
	Interface *WitInterface
	Elem      *WitType
	Ok        *WitType
	Err       *WitType
	Elems     []*WitType
	Fields    []WitNamed
	Cases     []WitCase
	Labels    []string
	Methods   []*WitFunc
}

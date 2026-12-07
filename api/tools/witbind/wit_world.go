package main

type WitWorld struct {
	ID         string
	Name       string
	Package    *WitPackage
	Imports    []*WitInterface
	Exports    []*WitInterface
	importRefs []WitInterfaceRef
	exportRefs []WitInterfaceRef
}

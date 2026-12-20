package main

type WitWorld struct {
	ID         string
	Name       string
	Package    WitPackageID
	Imports    []*WitInterface
	Exports    []*WitInterface
	ImportRefs []WitInterfaceRef
	ExportRefs []WitInterfaceRef
}

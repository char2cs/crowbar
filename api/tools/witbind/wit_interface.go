package witbind

type WitInterface struct {
	ID      string
	Name    string
	Package *WitPackage
	Uses    []WitUse
	Types   []*WitType
	Funcs   []*WitFunc
}

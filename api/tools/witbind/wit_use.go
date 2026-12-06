package witbind

type WitUse struct {
	Ref   WitInterfaceRef
	Name  string
	Alias string
	From  *WitInterface
}

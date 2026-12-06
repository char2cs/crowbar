package witbind

type WitFunc struct {
	Name     string
	Kind     WitFuncKind
	Params   []WitParam
	Result   *WitType
	Resource *WitType
}

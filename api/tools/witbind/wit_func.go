package main

type WitFunc struct {
	Name     string
	Kind     WitFuncKind
	Params   []WitNamed
	Result   *WitType
	Resource *WitType
}

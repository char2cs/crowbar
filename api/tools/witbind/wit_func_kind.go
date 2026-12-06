package witbind

type WitFuncKind int

const (
	WitFuncFree WitFuncKind = iota
	WitFuncMethod
	WitFuncStatic
	WitFuncConstructor
)

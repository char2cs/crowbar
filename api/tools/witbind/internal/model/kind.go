package model

type Kind int

const (
	KindPrimitive Kind = iota
	KindNamed
	KindAlias
	KindRecord
	KindVariant
	KindEnum
	KindFlags
	KindResource
	KindList
	KindOption
	KindResult
	KindTuple
	KindOwn
	KindBorrow
)

type FuncKind int

const (
	FuncFree FuncKind = iota
	FuncMethod
	FuncStatic
	FuncConstructor
)

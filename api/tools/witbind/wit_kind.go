package witbind

type WitKind int

const (
	WitKindPrimitive WitKind = iota
	WitKindNamed
	WitKindAlias
	WitKindRecord
	WitKindVariant
	WitKindEnum
	WitKindFlags
	WitKindResource
	WitKindList
	WitKindOption
	WitKindResult
	WitKindTuple
	WitKindOwn
	WitKindBorrow
)

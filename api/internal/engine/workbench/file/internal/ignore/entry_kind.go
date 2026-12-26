package ignore

type entryKind int

const (
	ignoreKindFile entryKind = iota
	ignoreKindDir
)

package ignore

type ignoreEntryKind int

const (
	ignoreKindFile ignoreEntryKind = iota
	ignoreKindDir
)

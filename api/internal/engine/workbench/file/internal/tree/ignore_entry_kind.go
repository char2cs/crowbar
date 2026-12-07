package tree

type ignoreEntryKind int

const (
	ignoreKindFile ignoreEntryKind = iota
	ignoreKindDir
)

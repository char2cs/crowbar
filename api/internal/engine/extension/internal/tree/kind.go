package tree

type Kind int

const (
	KindFile Kind = iota
	KindDir
	KindSymlink
	KindOther
)

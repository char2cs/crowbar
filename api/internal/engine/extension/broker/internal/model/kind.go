package model

type Kind int

const (
	KindFile Kind = iota
	KindDir
	KindSymlink
	KindOther
)

package model

type chainNext uint8

const (
	nextBreaks chainNext = iota
	nextWraps
	nextWrapsWide
)

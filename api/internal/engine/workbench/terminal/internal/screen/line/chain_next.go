package line

type ChainNext uint8

const (
	NextBreaks ChainNext = iota
	NextWraps
	NextWrapsWide
)

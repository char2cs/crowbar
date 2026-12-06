package lexer

const cLineMarker = "//"

func C(src []byte) []int {
	return Slashed(src, cLineMarker)
}

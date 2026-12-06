package lexer

const witLineMarker = "//"

func WIT(src []byte) []int {
	return Slashed(src, witLineMarker)
}

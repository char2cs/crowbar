package lexer

const goModLineMarker = "//"

func GoMod(src []byte) []int {
	return Slashed(src, goModLineMarker)
}

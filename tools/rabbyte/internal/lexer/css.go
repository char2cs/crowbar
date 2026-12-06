package lexer

func CSS(src []byte) []int {
	return Slashed(src, "")
}

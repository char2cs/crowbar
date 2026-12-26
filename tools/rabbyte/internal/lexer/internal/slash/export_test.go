package slash

func Scan(
	src []byte,
	lineMarker string,
) []int {
	return scan(src, lineMarker)
}

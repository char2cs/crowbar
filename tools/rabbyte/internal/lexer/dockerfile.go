package lexer

import "github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"

func Dockerfile(src []byte) (lines []int) {
	cur := cursor.New(src)
	for !cur.Done() {
		for cur.Byte() == ' ' || cur.Byte() == '\t' {
			cur.Step()
		}
		if cur.Byte() == '#' {
			lines = append(lines, cur.Line())
		}
		cur.SkipLine()
		cur.Step()
	}
	return lines
}

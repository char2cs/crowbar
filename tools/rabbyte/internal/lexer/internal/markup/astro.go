package markup

import (
	"github.com/char2cs/crowbar/tools/rabbyte/internal/cursor"
	"github.com/char2cs/crowbar/tools/rabbyte/internal/lexer/internal/script"
)

func Astro(src []byte) []int {
	position := cursor.New(src)
	lines := script.Frontmatter(position)
	markup := &htmlState{cursor: position, expressions: true}
	for !position.Done() {
		markup.token()
	}
	return append(lines, markup.lines...)
}

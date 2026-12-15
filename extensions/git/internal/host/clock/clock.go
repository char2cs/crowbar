package clock

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

func New(imports Imports) cli.Clock {
	return wall{imports: imports}
}

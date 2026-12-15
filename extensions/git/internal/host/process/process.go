package process

import "github.com/char2cs/crowbar/extensions/git/internal/cli"

func New(imports Imports) cli.Process {
	return port{imports: imports}
}

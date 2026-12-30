package fault

import "github.com/char2cs/crowbar/extensions/guest/problem"

type telling struct {
	kind     problem.ErrorKind
	sentence string
	signs    []string
}

package rowaction

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

type Facts struct {
	ID     string
	Key    string
	Space  string
	Branch string
	Path   string
	Phase  record.Phase
	Detail string
}

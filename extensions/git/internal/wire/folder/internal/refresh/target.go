package refresh

import "github.com/char2cs/crowbar/extensions/git/internal/folder"

type Target struct {
	Space  string
	Stored folder.Stored
	Owner  folder.Owner
	Path   string
}

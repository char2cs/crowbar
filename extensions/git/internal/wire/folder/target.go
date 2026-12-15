package folder

import "github.com/char2cs/crowbar/extensions/git/internal/folder"

type target struct {
	space  string
	stored folder.Stored
	owner  folder.Owner
	path   string
}

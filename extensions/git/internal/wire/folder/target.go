package folder

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

type target struct {
	space  string
	stored store.Stored
	owner  owner.Owner
	path   string
}

package trial

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

type Attempt struct {
	Space    string
	Repo     string
	Branch   string
	Spec     spec.Spec
	Parent   lineage.Parent
	State    RetryState
	Strategy strategy
}

package trial

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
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

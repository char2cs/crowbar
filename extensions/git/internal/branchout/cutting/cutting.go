package cutting

import (
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
)

type Cutting struct {
	Space      string
	Thread     string
	Turn       string
	Cwd        string
	Branch     string
	Repository string
	Key        string
	Path       string
	Root       string
	Parent     string
}

func (c Cutting) Spec() record.Spec {
	return record.Spec{
		Key:       c.Key,
		Parent:    &c.Parent,
		Path:      &c.Path,
		Style:     record.Style{Font: record.FontText, Label: c.Branch, TitleFrom: record.TitleFromThread},
		State:     record.State{Phase: record.PhaseReady},
		ForThread: &c.Thread,
	}
}

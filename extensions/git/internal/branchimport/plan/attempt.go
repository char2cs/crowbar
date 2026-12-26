package plan

import (
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
)

type Attempt struct {
	Space     string
	SpaceRoot string
	Repo      string
	Branch    string
	Path      string
	Key       string
	parent    string
	Thread    *string
	Rev       uint64
}

func (a Attempt) Spec(state record.State) record.Spec {
	path := a.Path
	parent := a.parent
	return record.Spec{
		Key:       a.Key,
		Parent:    &parent,
		Path:      &path,
		Style:     record.Style{Font: record.FontText, Label: a.Branch, TitleFrom: record.TitleFromThread},
		State:     state,
		ForThread: a.Thread,
	}
}

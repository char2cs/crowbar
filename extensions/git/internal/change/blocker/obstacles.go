package blocker

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/change/folder"
)

const (
	nothingToMerge  = "Nothing to merge yet — this branch has no changes."
	uncommittedText = "uncommitted change"
	commitFirst     = "%s — commit them first."
	noParentText    = "This branch has no parent to merge into."
	conflictsText   = "Conflicts with %s — resolve them first."
	protectedText   = "%s is protected — open a pull request instead."
	openThreadText  = "open thread"
	resolveFirst    = "%s must be resolved before merging."
)

type Obstacles struct {
	Files       int
	Uncommitted int
	OpenThreads int
	Conflicted  bool
	Parent      folder.Ancestor
}

func (o Obstacles) Reason() *string {
	for _, text := range []string{o.changeReason(), o.parentReason(), o.threadReason()} {
		if text != "" {
			return &text
		}
	}
	return nil
}

func (o Obstacles) changeReason() string {
	if o.Files == 0 && o.Uncommitted == 0 {
		return nothingToMerge
	}
	if o.Uncommitted > 0 {
		return fmt.Sprintf(commitFirst, plural(o.Uncommitted, uncommittedText))
	}
	return ""
}

func (o Obstacles) parentReason() string {
	if !o.Parent.Found {
		return noParentText
	}
	if o.Parent.Folder.Branch == "" {
		return ""
	}
	if o.Conflicted {
		return fmt.Sprintf(conflictsText, o.Parent.Folder.Branch)
	}
	if o.Parent.Folder.Locked {
		return fmt.Sprintf(protectedText, o.Parent.Folder.Branch)
	}
	return ""
}

func (o Obstacles) threadReason() string {
	if o.OpenThreads == 0 {
		return ""
	}
	return fmt.Sprintf(resolveFirst, plural(o.OpenThreads, openThreadText))
}

func plural(
	count int,
	noun string,
) string {
	if count == 1 {
		return fmt.Sprintf("%d %s", count, noun)
	}
	return fmt.Sprintf("%d %ss", count, noun)
}

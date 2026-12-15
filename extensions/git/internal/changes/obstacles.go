package change

import "fmt"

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

type obstacles struct {
	files       int
	uncommitted int
	openThreads int
	conflicted  bool
	parent      ancestor
}

func (o obstacles) reason() *string {
	for _, text := range []string{o.changeReason(), o.parentReason(), o.threadReason()} {
		if text != "" {
			return &text
		}
	}
	return nil
}

func (o obstacles) changeReason() string {
	if o.files == 0 && o.uncommitted == 0 {
		return nothingToMerge
	}
	if o.uncommitted > 0 {
		return fmt.Sprintf(commitFirst, plural(o.uncommitted, uncommittedText))
	}
	return ""
}

func (o obstacles) parentReason() string {
	if !o.parent.found {
		return noParentText
	}
	if o.conflicted {
		return fmt.Sprintf(conflictsText, o.parent.folder.Branch)
	}
	if o.parent.folder.Locked {
		return fmt.Sprintf(protectedText, o.parent.folder.Branch)
	}
	return ""
}

func (o obstacles) threadReason() string {
	if o.openThreads == 0 {
		return ""
	}
	return fmt.Sprintf(resolveFirst, plural(o.openThreads, openThreadText))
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

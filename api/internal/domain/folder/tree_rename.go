package folder

import "strings"

func (t Tree) Rename(
	id string,
	label string,
) (
	renamed Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "rename folder " + id
	if !found {
		return Tree{}, missing(operation)
	}
	if !stored.owner.IsUser() {
		return Tree{}, ownerOnly(operation)
	}
	label = strings.TrimSpace(label)
	if label == "" {
		return Tree{}, nameRequired(operation)
	}
	stored.Style.Label = label
	stored.Rev++
	renamed = t.clone()
	renamed.folders[id] = stored
	return renamed, nil
}

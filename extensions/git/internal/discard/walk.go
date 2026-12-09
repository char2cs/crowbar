package discard

type walk struct {
	children map[string][]Folder
	seen     map[string]bool
	order    []Folder
}

func postOrder(
	members []Folder,
	roots []Folder,
) []Folder {
	w := &walk{children: map[string][]Folder{}, seen: map[string]bool{}}
	for _, member := range members {
		w.children[member.Parent] = append(w.children[member.Parent], member)
	}
	for _, root := range roots {
		w.visit(root)
	}
	return w.order
}

func (w *walk) visit(folder Folder) {
	if w.seen[folder.Key] {
		return
	}
	w.seen[folder.Key] = true
	for _, child := range w.children[folder.Key] {
		w.visit(child)
	}
	w.order = append(w.order, folder)
}

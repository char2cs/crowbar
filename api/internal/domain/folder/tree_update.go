package folder

func (t Tree) Update(
	id string,
	update Update,
) (
	updated Tree,
	err error,
) {
	stored, found := t.folders[id]
	operation := "update folder " + id
	if !found {
		return Tree{}, missing(operation)
	}
	if err = t.checkUpdate(stored, update, operation); err != nil {
		return Tree{}, err
	}
	previousParent := stored.Parent
	stored = stored.updatedBy(update)
	updated = t.clone()
	updated.folders[id] = stored
	if previousParent != update.Parent {
		updated.renumber(previousParent)
		updated.arrange(Row{Kind: RowFolder, ID: id}, update.Parent, len(t.Children(update.Parent)))
	}
	return updated.revised(t), nil
}

func (t Tree) checkUpdate(
	stored Folder,
	update Update,
	operation string,
) error {
	if update.Rev != stored.Rev {
		return stale(operation)
	}
	if err := update.Style.check(operation); err != nil {
		return err
	}
	if err := checkForThread(stored, update, operation); err != nil {
		return err
	}
	if t.pathLocked(stored, update) {
		return pathHeld(operation)
	}
	return t.checkReparent(stored, update, operation)
}

func checkForThread(
	stored Folder,
	update Update,
	operation string,
) error {
	replaces := update.ForThread != "" && update.ForThread != stored.forThread
	if stored.forThread != "" && replaces {
		return forThreadOnce(operation)
	}
	return nil
}

func (t Tree) pathLocked(
	stored Folder,
	update Update,
) bool {
	changes := stored.Path != "" && stored.Path != update.Path
	return changes && t.holdsThreads(stored.ID)
}

func (t Tree) holdsThreads(
	folder string,
) bool {
	for _, placed := range t.threads {
		if placed.Folder == folder {
			return true
		}
	}
	return false
}

func (t Tree) checkReparent(
	stored Folder,
	update Update,
	operation string,
) error {
	if update.Parent == stored.Parent {
		return nil
	}
	if err := t.checkFolderParent(update.Parent, operation); err != nil {
		return err
	}
	if t.inside(stored.ID, update.Parent) {
		return cycle(operation)
	}
	return nil
}

func (f Folder) updatedBy(
	update Update,
) Folder {
	f.Parent = update.Parent
	f.Path = update.Path
	f.Style = update.Style
	f.State = update.State
	f.Detached = false
	f.Rev++
	if update.ForThread != "" {
		f.forThread = update.ForThread
	}
	return f
}

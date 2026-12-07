package contribution

func checkReferences(set Set) error {
	declared := declaredIDs(set)
	folders := member(keyContrib, "folders")
	err := requireDeclared(member(folders, "rename"), set.Folders.Rename, declared)
	if err != nil {
		return err
	}
	if err = requireDeclared(member(folders, "icon"), set.Folders.Icon, declared); err != nil {
		return err
	}
	if err = requireDeclared(member(folders, "remove"), set.Folders.Remove, declared); err != nil {
		return err
	}
	if err = checkCloseReferences(set, declared); err != nil {
		return err
	}
	return checkOpenReferences(set, declared)
}

func checkCloseReferences(
	set Set,
	declared []string,
) error {
	key := member(keyContrib, "actions")
	for index, action := range set.Actions {
		if action.Opens == nil {
			continue
		}
		at := member(member(element(key, index), "opens"), "on-close")
		if err := requireDeclared(at, action.Opens.OnClose, declared); err != nil {
			return err
		}
	}
	return nil
}

func checkOpenReferences(
	set Set,
	declared []string,
) error {
	key := member(keyContrib, "attachment-types")
	for index, attachment := range set.AttachmentTypes {
		at := element(key, index)
		if err := requireFields(field{key: member(at, "id"), value: attachment.ID}); err != nil {
			return err
		}
		if err := requireDeclared(member(at, "open"), attachment.Open, declared); err != nil {
			return err
		}
	}
	return nil
}

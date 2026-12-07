package contribution

func checkFolders(set Set) error {
	key := member(keyContrib, "folders")
	sources := member(key, "icon-sources")
	ids := make([]string, 0, len(set.Folders.IconSources))
	for index, source := range set.Folders.IconSources {
		at := element(sources, index)
		err := requireFields(
			field{key: member(at, "id"), value: source.ID},
			field{key: member(at, "label"), value: source.Label},
			field{key: member(at, "icon"), value: source.Icon},
		)
		if err != nil {
			return err
		}
		ids = append(ids, source.ID)
	}
	return rejectDuplicate(sources, ids)
}

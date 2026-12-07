package manifest

func validateFolders(parsed Manifest) error {
	sources := parsed.Contributes.Folders.IconSources
	key := member(member(keyContrib, "folders"), "icon-sources")
	ids := make([]string, 0, len(sources))
	for index, source := range sources {
		err := requireFields(
			required{key: indexed(key, index, "id"), value: source.ID},
			required{key: indexed(key, index, "label"), value: source.Label},
			required{key: indexed(key, index, "icon"), value: source.Icon},
		)
		if err != nil {
			return err
		}
		ids = append(ids, source.ID)
	}
	return rejectDuplicate(key, ids)
}

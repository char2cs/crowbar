package manifest

import (
	"slices"
)

func validateReferences(parsed Manifest) error {
	contributes := parsed.Contributes
	declared := declaredActionIDs(contributes)
	if err := rejectDuplicate(member(keyContrib, "actions"), declared); err != nil {
		return err
	}
	for _, reference := range handlerReferences(contributes) {
		if reference.value != "" && !slices.Contains(declared, reference.value) {
			return rejectf(reference.key, reasonUnknownRef, reference.value)
		}
	}
	return nil
}

func declaredActionIDs(contributes Contributes) (ids []string) {
	ids = make([]string, 0, len(contributes.Actions)+len(contributes.Handlers)+len(contributes.Commands))
	for _, action := range contributes.Actions {
		ids = append(ids, action.ID)
	}
	ids = append(ids, contributes.Handlers...)
	for _, command := range contributes.Commands {
		ids = append(ids, command.ID)
	}
	return ids
}

func handlerReferences(contributes Contributes) []required {
	folders := member(keyContrib, "folders")
	references := []required{
		{key: member(folders, "rename"), value: contributes.Folders.Rename},
		{key: member(folders, "icon"), value: contributes.Folders.Icon},
		{key: member(folders, "remove"), value: contributes.Folders.Remove},
	}
	references = append(references, closeReferences(contributes.Actions)...)
	return append(references, openReferences(contributes.AttachmentTypes)...)
}

func closeReferences(actions []Action) (references []required) {
	key := member(keyContrib, "actions")
	for index, action := range actions {
		if action.Opens != nil {
			references = append(references, required{
				key:   member(indexed(key, index, "opens"), "on-close"),
				value: action.Opens.OnClose,
			})
		}
	}
	return references
}

func openReferences(attachments []AttachmentType) (references []required) {
	key := member(keyContrib, "attachment-types")
	for index, attachment := range attachments {
		references = append(references, required{
			key:   indexed(key, index, "open"),
			value: attachment.Open,
		})
	}
	return references
}

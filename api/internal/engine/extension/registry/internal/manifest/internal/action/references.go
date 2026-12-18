package action

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func CheckReferences(parsed document.Manifest) error {
	contributes := parsed.Contributes
	declared := declaredActionIDs(contributes)
	if err := refuse.Duplicate(refuse.Member(refuse.KeyContrib, "actions"), declared); err != nil {
		return err
	}
	for _, reference := range handlerReferences(contributes) {
		if reference.Value != "" && !slices.Contains(declared, reference.Value) {
			return refuse.Rejectf(reference.Key, reasonUnknownRef, reference.Value)
		}
	}
	return nil
}

func declaredActionIDs(contributes document.Contributes) (ids []string) {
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

func handlerReferences(contributes document.Contributes) []refuse.Required {
	folders := refuse.Member(refuse.KeyContrib, "folders")
	references := []refuse.Required{
		{Key: refuse.Member(folders, "rename"), Value: contributes.Folders.Rename},
		{Key: refuse.Member(folders, "icon"), Value: contributes.Folders.Icon},
		{Key: refuse.Member(folders, "remove"), Value: contributes.Folders.Remove},
	}
	references = append(references, closeReferences(contributes.Actions)...)
	return append(references, openReferences(contributes.AttachmentTypes)...)
}

func closeReferences(actions []document.Action) (references []refuse.Required) {
	key := refuse.Member(refuse.KeyContrib, "actions")
	for index, action := range actions {
		if action.Opens != nil {
			references = append(references, refuse.Required{
				Key:   refuse.Member(refuse.Indexed(key, index, "opens"), "on-close"),
				Value: action.Opens.OnClose,
			})
		}
	}
	return references
}

func openReferences(attachments []document.AttachmentType) (references []refuse.Required) {
	key := refuse.Member(refuse.KeyContrib, "attachment-types")
	for index, attachment := range attachments {
		references = append(references, refuse.Required{
			Key:   refuse.Indexed(key, index, "open"),
			Value: attachment.Open,
		})
	}
	return references
}

package document

import (
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/flow"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/page"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/shortcut"
)

func CheckReferences(contributes Contributes) error {
	declared := declaredActionIDs(contributes)
	if err := refuse.Duplicate(refuse.Member(refuse.KeyContrib, "actions"), declared); err != nil {
		return err
	}
	if err := shortcut.Check(commandIDs(contributes), contributes.Shortcuts); err != nil {
		return err
	}
	for _, reference := range handlerReferences(contributes) {
		if reference.Value != "" && !slices.Contains(declared, reference.Value) {
			return refuse.Rejectf(reference.Key, refuse.ReasonUnknownRef, reference.Value)
		}
	}
	return nil
}

func declaredActionIDs(contributes Contributes) (ids []string) {
	ids = make([]string, 0, len(contributes.Actions)+len(contributes.Handlers)+len(contributes.Commands))
	for _, invoked := range contributes.Actions {
		ids = append(ids, invoked.ID)
	}
	ids = append(ids, contributes.Handlers...)
	return append(ids, commandIDs(contributes)...)
}

func commandIDs(contributes Contributes) (ids []string) {
	ids = make([]string, 0, len(contributes.Commands))
	for _, command := range contributes.Commands {
		ids = append(ids, command.ID)
	}
	return ids
}

func handlerReferences(contributes Contributes) []refuse.Required {
	folders := refuse.Member(refuse.KeyContrib, "folders")
	references := []refuse.Required{
		{Key: refuse.Member(folders, "rename"), Value: contributes.Folders.Rename},
		{Key: refuse.Member(folders, "icon"), Value: contributes.Folders.Icon},
		{Key: refuse.Member(folders, "remove"), Value: contributes.Folders.Remove},
	}
	references = append(references, closeReferences(contributes.Actions)...)
	references = append(references, submitReferences(contributes.Flows)...)
	return append(references, openReferences(contributes.AttachmentTypes)...)
}

func submitReferences(flows []flow.Declaration) (references []refuse.Required) {
	key := refuse.Member(refuse.KeyContrib, "flows")
	for index, declared := range flows {
		references = append(references, refuse.Required{
			Key:   refuse.Indexed(key, index, "submit"),
			Value: declared.Submit,
		})
	}
	return references
}

func closeReferences(actions []action.Declaration) (references []refuse.Required) {
	key := refuse.Member(refuse.KeyContrib, "actions")
	for index, invoked := range actions {
		if invoked.Opens != nil {
			references = append(references, refuse.Required{
				Key:   refuse.Member(refuse.Indexed(key, index, "opens"), "on-close"),
				Value: invoked.Opens.OnClose,
			})
		}
	}
	return references
}

func openReferences(attachments []page.AttachmentType) (references []refuse.Required) {
	key := refuse.Member(refuse.KeyContrib, "attachment-types")
	for index, attachment := range attachments {
		references = append(references, refuse.Required{
			Key:   refuse.Indexed(key, index, "open"),
			Value: attachment.Open,
		})
	}
	return references
}

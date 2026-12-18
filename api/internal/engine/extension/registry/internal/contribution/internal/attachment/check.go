package attachment

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"

func CheckOpens(
	attachments []AttachmentType,
	declared []string,
) error {
	key := check.Member(check.KeyContrib, "attachment-types")
	for index, attachment := range attachments {
		at := check.Element(key, index)
		if err := check.Fields(check.Field{Key: check.Member(at, "id"), Value: attachment.ID}); err != nil {
			return err
		}
		if err := check.Declared(check.Member(at, "open"), attachment.Open, declared); err != nil {
			return err
		}
	}
	return nil
}

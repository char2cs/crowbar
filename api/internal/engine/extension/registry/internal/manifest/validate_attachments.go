package manifest

import (
	"strings"
)

const (
	mimeSeparator = "/"
	reasonMime    = "%q is not a mime type"
	reasonNoMime  = "must list at least one mime type"
)

func validateAttachments(parsed Manifest) error {
	key := member(keyContrib, "attachment-types")
	ids := make([]string, 0, len(parsed.Contributes.AttachmentTypes))
	for index, attachment := range parsed.Contributes.AttachmentTypes {
		if err := validateAttachment(element(key, index), attachment); err != nil {
			return err
		}
		ids = append(ids, attachment.ID)
	}
	return rejectDuplicate(key, ids)
}

func validateAttachment(
	key string,
	attachment AttachmentType,
) error {
	err := requireFields(
		required{key: member(key, "id"), value: attachment.ID},
		required{key: member(key, "title"), value: attachment.Title},
		required{key: member(key, "icon"), value: attachment.Icon},
		required{key: member(key, "open"), value: attachment.Open},
	)
	if err != nil {
		return err
	}
	if len(attachment.Mime) == 0 {
		return reject(member(key, "mime"), reasonNoMime)
	}
	for _, mime := range attachment.Mime {
		if !strings.Contains(mime, mimeSeparator) {
			return rejectf(member(key, "mime"), reasonMime, mime)
		}
	}
	return nil
}

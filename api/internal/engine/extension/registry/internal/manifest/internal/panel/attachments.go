package panel

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	mimeSeparator = "/"
	reasonMime    = "%q is not a mime type"
	reasonNoMime  = "must list at least one mime type"
)

func CheckAttachments(parsed document.Manifest) error {
	key := refuse.Member(refuse.KeyContrib, "attachment-types")
	ids := make([]string, 0, len(parsed.Contributes.AttachmentTypes))
	for index, attachment := range parsed.Contributes.AttachmentTypes {
		if err := validateAttachment(refuse.Element(key, index), attachment); err != nil {
			return err
		}
		ids = append(ids, attachment.ID)
	}
	return refuse.Duplicate(key, ids)
}

func validateAttachment(
	key string,
	attachment document.AttachmentType,
) error {
	err := refuse.Fields(
		refuse.Required{Key: refuse.Member(key, "id"), Value: attachment.ID},
		refuse.Required{Key: refuse.Member(key, "title"), Value: attachment.Title},
		refuse.Required{Key: refuse.Member(key, "icon"), Value: attachment.Icon},
		refuse.Required{Key: refuse.Member(key, "open"), Value: attachment.Open},
	)
	if err != nil {
		return err
	}
	if len(attachment.Mime) == 0 {
		return refuse.Reject(refuse.Member(key, "mime"), reasonNoMime)
	}
	for _, mime := range attachment.Mime {
		if !strings.Contains(mime, mimeSeparator) {
			return refuse.Rejectf(refuse.Member(key, "mime"), reasonMime, mime)
		}
	}
	return nil
}

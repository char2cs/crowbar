package page

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	mimeSeparator = "/"
	reasonMime    = "%q is not a mime type"
	reasonNoMime  = "must list at least one mime type"
)

type AttachmentType struct {
	ID    string   `yaml:"id"`
	Title string   `yaml:"title"`
	Icon  string   `yaml:"icon"`
	Mime  []string `yaml:"mime"`
	Open  string   `yaml:"open"`
}

func CheckAttachments(attachments []AttachmentType) error {
	key := refuse.Member(refuse.KeyContrib, "attachment-types")
	ids := make([]string, 0, len(attachments))
	for index, attachment := range attachments {
		if err := validateAttachment(refuse.Element(key, index), attachment); err != nil {
			return err
		}
		ids = append(ids, attachment.ID)
	}
	return refuse.Duplicate(key, ids)
}

func validateAttachment(
	key string,
	attachment AttachmentType,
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

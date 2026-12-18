package identity

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/charset"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/world"
)

const (
	IDJoiner        = '-'
	reasonIdentity  = "must start with a lowercase letter and use lowercase letters, digits and dashes"
	reasonSemver    = "must be <major>.<minor>.<patch>"
	reasonOneLine   = "must be one line"
	reasonNegative  = "must not be negative"
	reasonSchema    = "must be %d"
	lineBreakValues = "\r\n"
)

func Check(parsed document.Manifest) error {
	if parsed.Manifest != world.SupportedManifest {
		return refuse.Rejectf(refuse.KeyManifest, reasonSchema, world.SupportedManifest)
	}
	if !charset.IsIdentifier(parsed.ID, IDJoiner) {
		return refuse.Reject(refuse.KeyID, reasonIdentity)
	}
	if err := refuse.Fields(
		refuse.Required{Key: refuse.KeyName, Value: parsed.Name},
		refuse.Required{Key: refuse.KeyAuthor, Value: parsed.Author},
		refuse.Required{Key: refuse.KeyDesc, Value: parsed.Description},
	); err != nil {
		return err
	}
	return validateIdentityShape(parsed)
}

func validateIdentityShape(parsed document.Manifest) error {
	if _, ok := world.ParseVersion(parsed.Version); !ok {
		return refuse.Reject(refuse.KeyVersion, reasonSemver)
	}
	if strings.ContainsAny(parsed.Description, lineBreakValues) {
		return refuse.Reject(refuse.KeyDesc, reasonOneLine)
	}
	if parsed.StorageVersion < 0 {
		return refuse.Reject(refuse.KeyStorage, reasonNegative)
	}
	return nil
}

package identity

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/check"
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

type Header struct {
	Manifest       int
	ID             string
	Name           string
	Version        string
	Author         string
	Description    string
	StorageVersion int
}

func Check(header Header) error {
	if header.Manifest != world.SupportedManifest {
		return refuse.Rejectf(refuse.KeyManifest, reasonSchema, world.SupportedManifest)
	}
	if !check.IsIdentifier(header.ID, IDJoiner) {
		return refuse.Reject(refuse.KeyID, reasonIdentity)
	}
	if err := refuse.Fields(
		refuse.Required{Key: refuse.KeyName, Value: header.Name},
		refuse.Required{Key: refuse.KeyAuthor, Value: header.Author},
		refuse.Required{Key: refuse.KeyDesc, Value: header.Description},
	); err != nil {
		return err
	}
	return validateIdentityShape(header)
}

func validateIdentityShape(header Header) error {
	if _, ok := world.ParseVersion(header.Version); !ok {
		return refuse.Reject(refuse.KeyVersion, reasonSemver)
	}
	if strings.ContainsAny(header.Description, lineBreakValues) {
		return refuse.Reject(refuse.KeyDesc, reasonOneLine)
	}
	if header.StorageVersion < 0 {
		return refuse.Reject(refuse.KeyStorage, reasonNegative)
	}
	return nil
}

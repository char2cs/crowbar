package manifest

import (
	"strings"
)

const (
	idJoiner        = '-'
	reasonIdentity  = "must start with a lowercase letter and use lowercase letters, digits and dashes"
	reasonSemver    = "must be <major>.<minor>.<patch>"
	reasonOneLine   = "must be one line"
	reasonNegative  = "must not be negative"
	reasonSchema    = "must be %d"
	lineBreakValues = "\r\n"
)

func validateIdentity(parsed Manifest) error {
	if parsed.Manifest != SupportedManifest {
		return rejectf(keyManifest, reasonSchema, SupportedManifest)
	}
	if !isIdentifier(parsed.ID, idJoiner) {
		return reject(keyID, reasonIdentity)
	}
	if err := requireFields(
		required{key: keyName, value: parsed.Name},
		required{key: keyAuthor, value: parsed.Author},
		required{key: keyDesc, value: parsed.Description},
	); err != nil {
		return err
	}
	return validateIdentityShape(parsed)
}

func validateIdentityShape(parsed Manifest) error {
	if _, ok := parseVersion(parsed.Version); !ok {
		return reject(keyVersion, reasonSemver)
	}
	if strings.ContainsAny(parsed.Description, lineBreakValues) {
		return reject(keyDesc, reasonOneLine)
	}
	if parsed.StorageVersion < 0 {
		return reject(keyStorage, reasonNegative)
	}
	return nil
}

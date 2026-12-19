package setting

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/document"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

const (
	typeBoolean       = "boolean"
	typeString        = "string"
	typeNumber        = "number"
	typePath          = "path"
	scopeGlobal       = "global"
	scopeSpace        = "space"
	reasonKeyPrefix   = "must start with %q"
	reasonDefaultType = "default must be a %s"
)

func CheckSettings(parsed document.Manifest) error {
	key := refuse.Member(refuse.KeyContrib, "settings")
	keys := make([]string, 0, len(parsed.Contributes.Settings))
	for index, setting := range parsed.Contributes.Settings {
		if err := validateSetting(parsed.ID, refuse.Element(key, index), setting); err != nil {
			return err
		}
		keys = append(keys, setting.Key)
	}
	return refuse.Duplicate(key, keys)
}

func validateSetting(
	extensionID string,
	key string,
	setting document.Setting,
) error {
	prefix := extensionID + "."
	if !strings.HasPrefix(setting.Key, prefix) || setting.Key == prefix {
		return refuse.Rejectf(refuse.Member(key, "key"), reasonKeyPrefix, prefix)
	}
	err := refuse.Fields(refuse.Required{Key: refuse.Member(key, "title"), Value: setting.Title})
	if err != nil {
		return err
	}
	if err = refuse.OneOf(refuse.Member(key, "type"), setting.Type, typeBoolean, typeString, typeNumber, typePath); err != nil {
		return err
	}
	if err = refuse.OneOf(refuse.Member(key, "scope"), setting.Scope, scopeGlobal, scopeSpace); err != nil {
		return err
	}
	return validateDefault(refuse.Member(key, "default"), setting)
}

func validateDefault(
	key string,
	setting document.Setting,
) error {
	if matchesType(setting.Type, setting.Default) {
		return nil
	}
	return refuse.Rejectf(key, reasonDefaultType, setting.Type)
}

func matchesType(
	settingType string,
	value any,
) bool {
	switch settingType {
	case typeBoolean:
		_, matches := value.(bool)
		return matches
	case typeNumber:
		return isNumber(value)
	}
	_, matches := value.(string)
	return matches
}

func isNumber(value any) bool {
	switch value.(type) {
	case int, int64, uint64, float64:
		return true
	}
	return false
}

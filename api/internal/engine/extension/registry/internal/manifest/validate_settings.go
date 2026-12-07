package manifest

import (
	"strings"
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

func validateSettings(parsed Manifest) error {
	key := member(keyContrib, "settings")
	keys := make([]string, 0, len(parsed.Contributes.Settings))
	for index, setting := range parsed.Contributes.Settings {
		if err := validateSetting(parsed.ID, element(key, index), setting); err != nil {
			return err
		}
		keys = append(keys, setting.Key)
	}
	return rejectDuplicate(key, keys)
}

func validateSetting(
	extensionID string,
	key string,
	setting Setting,
) error {
	prefix := extensionID + "."
	if !strings.HasPrefix(setting.Key, prefix) || setting.Key == prefix {
		return rejectf(member(key, "key"), reasonKeyPrefix, prefix)
	}
	err := requireFields(required{key: member(key, "title"), value: setting.Title})
	if err != nil {
		return err
	}
	if err = requireOneOf(member(key, "type"), setting.Type, typeBoolean, typeString, typeNumber, typePath); err != nil {
		return err
	}
	if err = requireOneOf(member(key, "scope"), setting.Scope, scopeGlobal, scopeSpace); err != nil {
		return err
	}
	return validateDefault(member(key, "default"), setting)
}

func validateDefault(
	key string,
	setting Setting,
) error {
	if matchesType(setting.Type, setting.Default) {
		return nil
	}
	return rejectf(key, reasonDefaultType, setting.Type)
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

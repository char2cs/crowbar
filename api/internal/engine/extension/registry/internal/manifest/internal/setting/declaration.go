package setting

import (
	"strings"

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

type Declaration struct {
	Key         string `yaml:"key"`
	Section     string `yaml:"section"`
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Type        string `yaml:"type"`
	Default     any    `yaml:"default"`
	Scope       string `yaml:"scope"`
}

func Check(
	extensionID string,
	settings []Declaration,
) error {
	key := refuse.Member(refuse.KeyContrib, "settings")
	keys := make([]string, 0, len(settings))
	for index, setting := range settings {
		if err := validateSetting(extensionID, refuse.Element(key, index), setting); err != nil {
			return err
		}
		keys = append(keys, setting.Key)
	}
	return refuse.Duplicate(key, keys)
}

func validateSetting(
	extensionID string,
	key string,
	setting Declaration,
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

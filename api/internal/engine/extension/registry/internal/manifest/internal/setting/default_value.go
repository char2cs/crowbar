package setting

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/manifest/internal/refuse"
)

func validateDefault(
	key string,
	setting Declaration,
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

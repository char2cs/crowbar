package mapfield

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapexpr"
)

func LookupKind(
	kinds map[string]string,
	key string,
) (
	string,
	bool,
) {
	for {
		if kind, ok := kinds[key]; ok {
			return kind, true
		}
		cut := strings.LastIndex(key, mapexpr.KeySeparator)
		if cut < 0 {
			return "", false
		}
		key = key[:cut]
	}
}

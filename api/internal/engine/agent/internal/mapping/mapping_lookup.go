package mapping

import "strings"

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
		cut := strings.LastIndex(key, keySeparator)
		if cut < 0 {
			return "", false
		}
		key = key[:cut]
	}
}

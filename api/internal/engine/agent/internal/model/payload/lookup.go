package payload

import "strings"

const KeySeparator = "/"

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
		cut := strings.LastIndex(key, KeySeparator)
		if cut < 0 {
			return "", false
		}
		key = key[:cut]
	}
}

package apistate

import "maps"

func CloneValues(values map[string]string) (out map[string]string) {
	out = make(map[string]string, len(values))
	maps.Copy(out, values)
	return out
}

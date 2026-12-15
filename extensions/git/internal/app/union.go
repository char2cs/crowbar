package app

import "fmt"

func union[V any](
	kind string,
	parts ...map[string]V,
) (
	merged map[string]V,
	err error,
) {
	merged = map[string]V{}
	for _, part := range parts {
		for id, handler := range part {
			if _, taken := merged[id]; taken {
				return nil, fmt.Errorf("app: duplicate %s %q", kind, id)
			}
			merged[id] = handler
		}
	}
	return merged, nil
}

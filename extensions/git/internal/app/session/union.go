package session

import "fmt"

func Union[K comparable, V any](
	kind string,
	parts ...map[K]V,
) (
	merged map[K]V,
	err error,
) {
	merged = map[K]V{}
	for _, part := range parts {
		if err = absorb(kind, merged, part); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

func absorb[K comparable, V any](
	kind string,
	merged map[K]V,
	part map[K]V,
) error {
	for id, handler := range part {
		if _, taken := merged[id]; taken {
			return fmt.Errorf("app: duplicate %s %q", kind, fmt.Sprint(id))
		}
		merged[id] = handler
	}
	return nil
}

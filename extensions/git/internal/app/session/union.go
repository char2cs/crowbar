package session

import "fmt"

func Union[V any](
	kind string,
	parts ...map[string]V,
) (
	merged map[string]V,
	err error,
) {
	merged = map[string]V{}
	for _, part := range parts {
		if err = absorb(kind, merged, part); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

func absorb[V any](
	kind string,
	merged map[string]V,
	part map[string]V,
) error {
	for id, handler := range part {
		if _, taken := merged[id]; taken {
			return fmt.Errorf("app: duplicate %s %q", kind, id)
		}
		merged[id] = handler
	}
	return nil
}

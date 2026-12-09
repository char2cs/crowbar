package forge

import (
	"encoding/json"
	"fmt"
)

func decode[T any](data string) (
	item T,
	err error,
) {
	if err = json.Unmarshal([]byte(data), &item); err != nil {
		return item, fmt.Errorf("unmarshal: %w", err)
	}
	return item, nil
}

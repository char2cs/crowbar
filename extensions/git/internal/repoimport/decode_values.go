package repoimport

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func decodeValues[T any](raw string) (
	values T,
	err error,
) {
	if raw == "" {
		return values, nil
	}
	if err = json.Unmarshal([]byte(raw), &values); err != nil {
		return values, guest.Invalid(fmt.Sprintf("values: %v", err))
	}
	return values, nil
}

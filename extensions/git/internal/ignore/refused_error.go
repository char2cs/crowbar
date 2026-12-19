package ignore

import (
	"fmt"
)

type RefusedError struct {
	Reason string
}

func (e RefusedError) Error() string {
	return fmt.Sprintf("ignore: refused: %s", e.Reason)
}

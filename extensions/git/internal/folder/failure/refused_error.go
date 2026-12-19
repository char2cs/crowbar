package failure

import "fmt"

type RefusedError struct {
	Reason string
}

func (e RefusedError) Error() string {
	return fmt.Sprintf("folder: refused: %s", e.Reason)
}

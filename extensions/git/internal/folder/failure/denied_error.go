package failure

import "fmt"

type DeniedError struct {
	Op string
}

func (e DeniedError) Error() string {
	return fmt.Sprintf("folder: %s: denied", e.Op)
}

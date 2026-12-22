package failure

import "fmt"

const NotRepositoryReason = "not a git repository"

type NotRepositoryError struct {
	Dir string
}

func (e NotRepositoryError) Error() string {
	return fmt.Sprintf("folder: %s: not a git repository", e.Dir)
}

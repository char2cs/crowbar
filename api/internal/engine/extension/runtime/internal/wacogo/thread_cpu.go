package wacogo

import "time"

type ThreadCPU interface {
	Used() (
		used time.Duration,
		err error,
	)
}

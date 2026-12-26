package port

import "time"

type Request struct {
	Cwd     string
	Args    []string
	Timeout time.Duration
}

const (
	TimeoutFetch       = 3 * time.Minute
	TimeoutFetchPrune  = 45 * time.Second
	TimeoutRemoteCheck = 30 * time.Second
)

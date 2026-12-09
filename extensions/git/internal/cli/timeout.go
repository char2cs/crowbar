package cli

import "time"

const (
	TimeoutLocal       = 60 * time.Second
	TimeoutFetch       = 3 * time.Minute
	TimeoutFetchPrune  = 45 * time.Second
	TimeoutRemoteCheck = 30 * time.Second
)

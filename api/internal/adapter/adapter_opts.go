package adapter

import "time"

type adapterOpts struct {
	homeDir string
	clock   func() time.Time
}

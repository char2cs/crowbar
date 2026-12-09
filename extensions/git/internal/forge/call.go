package forge

import "time"

type Call struct {
	Tool    string
	Cwd     string
	Args    []string
	Timeout time.Duration
}

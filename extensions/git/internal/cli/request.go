package cli

import "time"

type Request struct {
	Template string
	Cwd      string
	Args     []string
	Stdin    []byte
	Timeout  time.Duration
}

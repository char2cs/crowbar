package guest

import "time"

type Limits struct {
	Memory uint64
	CPU    map[string]time.Duration
}

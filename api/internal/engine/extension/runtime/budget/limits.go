package budget

import "time"

type Limits struct {
	CPU       time.Duration
	Wall      time.Duration
	PerExport map[string]time.Duration
}

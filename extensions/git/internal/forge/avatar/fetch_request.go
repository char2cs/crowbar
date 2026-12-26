package avatar

import "time"

type FetchRequest struct {
	URL     string
	Timeout time.Duration
}

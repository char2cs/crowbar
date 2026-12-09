package forge

import "time"

type FetchRequest struct {
	URL     string
	Timeout time.Duration
}

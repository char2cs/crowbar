package fake

import "time"

type fsNode struct {
	dir      bool
	data     []byte
	modified time.Time
}

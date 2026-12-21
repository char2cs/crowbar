package httpclient

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/httpwire"

type Streamer interface {
	Frames() <-chan httpwire.Frame
	Close() error
}

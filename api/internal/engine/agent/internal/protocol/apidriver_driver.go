package protocol

import (
	"context"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type ApidriverDriver struct {
	spec   *descriptor.Descriptor
	out    chan ApidriverEvent
	origin ApidriverOrigin
	dial   ApidriverDial
	policy ApidriverReconnect
	cancel context.CancelFunc

	connMu sync.RWMutex
	conn   *apidriverWire

	mu          sync.Mutex
	established bool
	remembered  map[string]string
	literals    mapping.OutboundLiterals
	frameValues map[string]apidriverFrameValue
	birth       map[string]string
	inflight    bool
	lastEvent   string
	lead        string
}

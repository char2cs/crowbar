package apiclient

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiframe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/apiwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type ApidriverDriver struct {
	spec   *descriptor.Descriptor
	out    chan apiframe.ApidriverEvent
	origin apiwire.ApidriverOrigin
	dial   apiwire.ApidriverDial
	policy apiwire.ApidriverReconnect
	cancel context.CancelFunc

	connMu sync.RWMutex
	conn   *apiwire.ApidriverWire

	mu          sync.Mutex
	established bool
	remembered  map[string]string
	literals    mapping.OutboundLiterals
	frameValues map[string]apiframe.ApidriverFrameValue
	birth       map[string]string
	inflight    bool
	lastEvent   string
	lead        string
}

const (
	apidriverCallIDKey   = "call_id"
	apidriverCallIDBytes = 16
)

func (drv *ApidriverDriver) Events() <-chan apiframe.ApidriverEvent { return drv.out }

func (drv *ApidriverDriver) Reply(
	askID json.RawMessage,
	rendered []byte,
) error {
	return drv.current().Reply(askID, json.RawMessage(rendered))
}

func (drv *ApidriverDriver) Send(
	ctx context.Context,
	canonical string,
	values map[string]string,
) error {
	merged, literals := drv.outboundValues(values)
	wireEvent, params, ok := mapping.NewOutbound(drv.spec).Typed(canonical, merged, literals)
	if !ok {
		return fmt.Errorf("apidriver: %s does not declare outbound event %q", drv.spec.ID, canonical)
	}
	if _, err := drv.current().Call(ctx, wireEvent, params); err != nil {
		return fmt.Errorf("apidriver: %s: %s: %w", drv.spec.ID, wireEvent, err)
	}
	return nil
}

func (drv *ApidriverDriver) Overflowed() bool { return drv.current().Overflowed() }

func (drv *ApidriverDriver) Close() error {
	drv.cancel()
	return drv.current().Close()
}

func (drv *ApidriverDriver) current() *apiwire.ApidriverWire {
	drv.connMu.RLock()
	defer drv.connMu.RUnlock()
	return drv.conn
}

func (drv *ApidriverDriver) originate() func(string) {
	if drv.origin == nil {
		return func(string) {}
	}
	return drv.origin()
}

func (drv *ApidriverDriver) outboundValues(values map[string]string) (
	merged map[string]string,
	literals mapping.OutboundLiterals,
) {
	drv.mu.Lock()
	defer drv.mu.Unlock()
	merged = apidriverCloneValues(drv.remembered)
	merged[apidriverCallIDKey] = newApidriverCallID()
	literals = maps.Clone(drv.literals)
	drv.addFrameValues(merged, literals)
	for key, value := range values {
		merged[key] = value
		delete(literals, key)
	}
	return merged, literals
}

func newApidriverCallID() string {
	var raw [apidriverCallIDBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		slog.Warn("apidriver: call id entropy", "err", err)
	}
	return hex.EncodeToString(raw[:])
}

func apidriverCloneValues(values map[string]string) (out map[string]string) {
	out = make(map[string]string, len(values))
	maps.Copy(out, values)
	return out
}

const apidriverAskIDField = "ask_id"

func (drv *ApidriverDriver) httpAskID(
	canonical string,
	params map[string]any,
) json.RawMessage {
	event := drv.spec.Events[canonical]
	if drv.spec.Runtime.API.Delivery != descriptor.APIDeliveryHTTP || event.ReplyRequest == "" {
		return nil
	}
	raw, err := json.Marshal(map[string]string{
		"request": event.ReplyRequest,
		"id":      apidriverAskIdentifier(event, params),
	})
	if err != nil {
		slog.Warn("apidriver: encode ask id", "provider", drv.spec.ID, "err", err)
		return nil
	}
	return raw
}

func apidriverAskIdentifier(
	event descriptor.EventSpec,
	params map[string]any,
) string {
	if event.API == nil {
		return ""
	}
	id, _ := mapping.Scalar(params, event.API.Map[apidriverAskIDField])
	return id
}

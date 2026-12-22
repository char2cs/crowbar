package api

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const (
	DeliveryStdio     = "stdio"
	DeliveryWebsocket = "websocket"
	DeliveryHTTP      = "http"
	FormatNDJSON      = "ndjson"
	FormatJSONRPCText = "jsonrpc_text"
	FormatSSE         = "sse"
)

type Spec struct {
	Protocol   string                 `yaml:"protocol"`
	Delivery   string                 `yaml:"delivery"`
	Format     string                 `yaml:"format"`
	Serve      []string               `yaml:"serve"`
	Attach     []string               `yaml:"attach"`
	Handshake  session.HandshakeSpec  `yaml:"handshake"`
	Connect    []string               `yaml:"connect"`
	ConnectMap wire.ConnectMap        `yaml:"connect_map"`
	StaticURL  string                 `yaml:"static_url"`
	Auth       AuthSpec               `yaml:"auth"`
	Requests   map[string]RequestSpec `yaml:"requests"`
	Stream     StreamSpec             `yaml:"stream"`
	Reconnect  session.ReconnectSpec  `yaml:"reconnect"`
	Remember   []FrameCapture         `yaml:"remember"`
}

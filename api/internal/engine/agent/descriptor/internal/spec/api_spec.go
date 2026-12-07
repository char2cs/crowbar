package spec

const (
	APIDeliveryStdio     = "stdio"
	APIDeliveryWebsocket = "websocket"
	APIDeliveryHTTP      = "http"
	APIFormatNDJSON      = "ndjson"
	APIFormatJSONRPCText = "jsonrpc_text"
	APIFormatSSE         = "sse"
)

type APISpec struct {
	Protocol   string                 `yaml:"protocol"`
	Delivery   string                 `yaml:"delivery"`
	Format     string                 `yaml:"format"`
	Serve      []string               `yaml:"serve"`
	Attach     []string               `yaml:"attach"`
	Handshake  HandshakeSpec          `yaml:"handshake"`
	Connect    []string               `yaml:"connect"`
	ConnectMap ConnectMap             `yaml:"connect_map"`
	StaticURL  string                 `yaml:"static_url"`
	Auth       AuthSpec               `yaml:"auth"`
	Requests   map[string]RequestSpec `yaml:"requests"`
	Stream     StreamSpec             `yaml:"stream"`
	Reconnect  ReconnectSpec          `yaml:"reconnect"`
	Remember   []FrameCapture         `yaml:"remember"`
}

package runtimespec

import "time"

const (
	WireKindJSONFile    = "json_file"
	WireKindConfigFlags = "config_flags"
	WireKindRelay       = "relay"

	MaxWireServers     = 1000
	MaxWireToolWaitSec = 86400
)

type MCPWireSpec struct {
	Kind           string   `yaml:"kind"`
	File           string   `yaml:"file"`
	Flag           string   `yaml:"flag"`
	Transport      string   `yaml:"transport"`
	AllowPrefix    string   `yaml:"allow_prefix"`
	AllowSuffix    string   `yaml:"allow_suffix"`
	Table          string   `yaml:"table"`
	TokenEnv       string   `yaml:"token_env"`
	ApprovalMode   string   `yaml:"approval_mode"`
	Settings       []string `yaml:"settings"`
	ToolTimeoutSec int      `yaml:"tool_timeout_sec"`
	MaxServers     *int     `yaml:"max_servers"`
	ToolWaitSec    *int     `yaml:"tool_wait_sec"`
}

func (w MCPWireSpec) Supported() bool {
	return KnownWireKind(w.Kind)
}

func (w MCPWireSpec) ServerLimit() int {
	return declared(w.MaxServers)
}

func (w MCPWireSpec) ToolWait() time.Duration {
	return time.Duration(declared(w.ToolWaitSec)) * time.Second
}

func declared(limit *int) int {
	if limit == nil {
		return 0
	}
	return *limit
}

func KnownWireKind(kind string) bool {
	return kind == WireKindJSONFile || kind == WireKindConfigFlags || kind == WireKindRelay
}

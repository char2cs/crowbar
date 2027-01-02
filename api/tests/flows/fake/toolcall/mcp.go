package toolcall

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/contract"
)

const (
	prefixedMCPName = "mcp__"
	prefixedJoiner  = "__"
	serverSeparator = "/"
	answerLimit     = 2000
)

type MCP struct {
	Tool string         `yaml:"tool"`
	Args map[string]any `yaml:"args"`
	Page string         `yaml:"page"`
	Show *bool          `yaml:"show"`
}

func (m MCP) Validate() error {
	return contract.RequireText("tool", m.Tool)
}

func (m MCP) Shown() bool {
	return m.Show == nil || *m.Show
}

func (m MCP) Target() (
	server string,
	tool string,
) {
	if prefixed, isPrefixed := strings.CutPrefix(m.Tool, prefixedMCPName); isPrefixed {
		return cutServer(prefixed, prefixedJoiner)
	}
	return cutServer(m.Tool, serverSeparator)
}

func (m MCP) Answer(
	result string,
) string {
	return fmt.Sprintf("`%s` answered:\n\n```json\n%s\n```", m.Tool, result[:min(len(result), answerLimit)])
}

func cutServer(
	name string,
	separator string,
) (
	server string,
	tool string,
) {
	server, tool, joined := strings.Cut(name, separator)
	if !joined {
		return "", name
	}
	return server, tool
}

package toolset

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/mcp"
)

const tabProperty = `"tab":{"type":"string","description":"Tab id from browser_tabs; optional when this chat has exactly one tab."}`

type browserSpec struct {
	name        string
	description string
	props       string
	required    []string
	noTab       bool
}

func (s browserSpec) schema() json.RawMessage {
	var props []string
	if !s.noTab {
		props = append(props, tabProperty)
	}
	if s.props != "" {
		props = append(props, s.props)
	}
	quoted := make([]string, 0, len(s.required))
	for _, name := range s.required {
		quoted = append(quoted, strconv.Quote(name))
	}
	return json.RawMessage(fmt.Sprintf(
		`{"type":"object","properties":{%s},"required":[%s],"additionalProperties":false}`,
		strings.Join(props, ","), strings.Join(quoted, ","),
	))
}

func (s browserSpec) tool() mcp.Tool {
	return mcp.Tool{Name: s.name, Description: s.description, InputSchema: s.schema()}
}

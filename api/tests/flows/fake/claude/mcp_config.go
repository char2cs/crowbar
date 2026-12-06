package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const inlineConfigPrefix = "{"

type MCPConfig map[string]MCPServer

func LoadMCPConfig(
	argument string,
) (
	config MCPConfig,
	err error,
) {
	if argument == "" {
		return MCPConfig{}, nil
	}
	raw := []byte(argument)
	if !strings.HasPrefix(strings.TrimSpace(argument), inlineConfigPrefix) {
		raw, err = os.ReadFile(filepath.Clean(argument))
		if err != nil {
			return nil, fmt.Errorf("load mcp config: %w", err)
		}
	}
	var document struct {
		Servers MCPConfig `json:"mcpServers"`
	}
	if err = json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("load mcp config: %w", err)
	}
	if document.Servers == nil {
		return MCPConfig{}, nil
	}
	return document.Servers, nil
}

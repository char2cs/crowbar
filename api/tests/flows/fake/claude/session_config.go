package main

import "github.com/char2cs/crowbar/api/tests/flows/fake/script"

type SessionConfig struct {
	ID      string
	Cwd     string
	Home    Home
	Script  script.Script
	Emitter Emitter
	Screen  *Screen
	Sleeper Sleeper
	Input   *Input
	MCP     *MCPClient
}

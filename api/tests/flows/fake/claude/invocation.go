package main

import (
	"slices"
	"strings"
)

const (
	flagSettings     = "--settings"
	flagSessionID    = "--session-id"
	flagResume       = "--resume"
	flagMCPConfig    = "--mcp-config"
	flagVersion      = "--version"
	argsSeparator    = "--"
	subcommandPlugin = "plugin"
	promptJoiner     = "\n\n"
)

type Invocation struct {
	Settings  string
	SessionID string
	Resume    string
	MCPConfig string
	Prompt    string
	Version   bool
	Plugin    bool
}

func ParseInvocation(
	args []string,
) Invocation {
	return Invocation{
		Settings:  valueAfter(args, flagSettings),
		SessionID: valueAfter(args, flagSessionID),
		Resume:    valueAfter(args, flagResume),
		MCPConfig: valueAfter(args, flagMCPConfig),
		Prompt:    promptAfterSeparator(args),
		Version:   slices.Contains(args, flagVersion),
		Plugin:    len(args) > 0 && args[0] == subcommandPlugin,
	}
}

func valueAfter(
	args []string,
	flag string,
) string {
	at := slices.Index(args, flag)
	if at < 0 || at+1 >= len(args) {
		return ""
	}
	return args[at+1]
}

func promptAfterSeparator(
	args []string,
) string {
	at := slices.Index(args, argsSeparator)
	if at < 0 {
		return ""
	}
	return strings.Join(args[at+1:], promptJoiner)
}

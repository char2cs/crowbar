package main

import (
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/rpc"
)

const (
	configFlag    = "-c"
	serverTable   = "mcp_servers."
	urlKey        = "url"
	envNameKey    = "bearer_token_env_var"
	authorization = "Authorization"
	bearerPrefix  = "Bearer "
	assignment    = "="
)

func toolServers(
	args []string,
	lookup func(string) (string, bool),
) (
	config rpc.MCPConfig,
) {
	config = rpc.MCPConfig{}
	for index := 1; index < len(args); index++ {
		if args[index-1] == configFlag {
			addSetting(config, args[index], lookup)
		}
	}
	return config
}

func addSetting(
	config rpc.MCPConfig,
	setting string,
	lookup func(string) (string, bool),
) {
	rest, inTable := strings.CutPrefix(setting, serverTable)
	path, quoted, assigned := strings.Cut(rest, assignment)
	name, key, nested := strings.Cut(path, ".")
	value, err := strconv.Unquote(quoted)
	read := inTable && assigned && nested && err == nil
	if !read {
		return
	}
	server := config[name]
	switch key {
	case urlKey:
		server.URL = value
	case envNameKey:
		token, _ := lookup(value)
		server.Headers = map[string]string{authorization: bearerPrefix + token}
	default:
		return
	}
	config[name] = server
}

package mcpinject

import (
	"context"
	"strconv"
)

const (
	codexConfigFlag    = "-c"
	codexTokenEnv      = "CROWBAR_RUNNER_TOKEN"
	codexToolTimeout   = 600
	codexListChanged   = "features.mcp_tool_list_changed=true"
	codexApproveAction = `"approve"`
)

func (i *Injector) codex(
	_ context.Context,
	req Request,
	names []string,
) (
	injection Injection,
	err error,
) {
	base, token, err := i.runnerAccess(req, names)
	if err != nil {
		return Injection{}, err
	}
	var args []string
	for _, name := range names {
		args = append(args, codexServerArgs(base, req.RunnerID, name)...)
	}
	args = append(args, codexConfigFlag, codexListChanged)
	return Injection{Args: args, Env: []string{codexTokenEnv + "=" + token}}, nil
}

func codexServerArgs(
	base string,
	runnerID string,
	name string,
) []string {
	prefix := "mcp_servers." + name + "."
	args := []string{
		codexConfigFlag, prefix + "url=" + strconv.Quote(serverURL(base, runnerID, name)),
		codexConfigFlag, prefix + "bearer_token_env_var=" + strconv.Quote(codexTokenEnv),
		codexConfigFlag, prefix + "default_tools_approval_mode=" + codexApproveAction,
	}
	if name == coreServer {
		return args
	}
	return append(args, codexConfigFlag, prefix+"tool_timeout_sec="+strconv.Itoa(codexToolTimeout))
}

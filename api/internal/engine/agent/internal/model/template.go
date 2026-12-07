package model

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

const (
	shellSafe        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./:=@%+-"
	replacementWidth = 2
	permissionPrefix = "{permission."
	permissionSuffix = "}"
)

func (c TemplateCtx) HookURL() string {
	if c.HookBase == "" {
		return ""
	}
	scope := "/v0/projects/" + c.ProjectID + "/home"
	if c.RepoID != "" {
		scope = "/v0/projects/" + c.ProjectID + "/repos/" + c.RepoID
	}
	return c.HookBase + scope + "/chats/runners/" + c.Segid + "/hooks/" + c.Provider
}

func (c TemplateCtx) HookCurl() string {
	return "curl --fail --silent --show-error --config " + shellWord(filepath.Join(c.Tmp, "hook.curl"))
}

func (c TemplateCtx) RelayTokenFile() string {
	if c.RelayID == "" {
		return ""
	}
	return filepath.Join(c.RelayDir, c.RelayID+".token")
}

func (c TemplateCtx) ScopeFlags() string {
	flags := "--project=" + c.ProjectID + " --workspace=" + c.WorkspaceID
	if c.RepoID != "" {
		flags += " --repo=" + c.RepoID
	}
	if c.CrowbarHome != "" {
		flags += " --home=" + shellWord(c.CrowbarHome)
	}
	if c.DaemonHost != "" {
		flags += " --host=" + shellWord(c.DaemonHost)
	}
	return flags
}

func (c TemplateCtx) Replacer() *strings.Replacer {
	pairs := c.pairs()
	for k, v := range c.PermissionVars {
		pairs = append(pairs, permissionPrefix+k+permissionSuffix, v)
	}
	return strings.NewReplacer(pairs...)
}

func TemplateVars() (names []string) {
	pairs := TemplateCtx{}.pairs()
	names = make([]string, 0, len(pairs)/replacementWidth)
	for i := 0; i < len(pairs); i += replacementWidth {
		names = append(names, strings.Trim(pairs[i], "{}"))
	}
	return names
}

func (c TemplateCtx) pairs() []string {
	return []string{
		"{scope_flags}", c.ScopeFlags(),
		"{tmp}", c.Tmp,
		"{id}", c.ID,
		"{message}", c.Message,
		"{context}", c.Context,
		"{context_pointer}", c.ContextPointer,
		"{chat_id}", c.ChatID,
		"{gap_turns}", c.GapTurns,
		"{model}", c.Model,
		"{effort}", c.Effort,
		"{cwd}", c.Cwd,
		"{cwd_json}", jsonString(c.Cwd),
		"{crowbar_home}", c.CrowbarHome,
		"{attachments_dir}", c.AttachmentsDir,
		"{daemon_host}", c.DaemonHost,
		"{hook_url}", c.HookURL(),
		"{hook_curl}", c.HookCurl(),

		"{crowbar}", c.CrowbarBin,
		"{segid}", c.Segid,
		"{runner_token}", c.RunnerToken,
		"{relay_id}", c.RelayID,
		"{relay_token_file}", c.RelayTokenFile(),
		"{relay_token}", c.RelayToken,
		"{provider}", c.Provider,
		"{project_id}", c.ProjectID,
		"{repo_id}", c.RepoID,
		"{workspace_id}", c.WorkspaceID,
		"{session_id}", c.Session,
	}
}

func shellWord(s string) string {
	if s == "" || strings.Trim(s, shellSafe) == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func jsonString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

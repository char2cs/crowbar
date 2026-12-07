package model_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

func TestScopeFlags_IncludesHome(t *testing.T) {
	c := model.TemplateCtx{ProjectID: "p1", WorkspaceID: "w1", CrowbarHome: "/Users/x/.crowbar"}
	got := c.ScopeFlags()
	want := "--project=p1 --workspace=w1 --home=/Users/x/.crowbar"
	if got != want {
		t.Fatalf("ScopeFlags() = %q, want %q", got, want)
	}
}

func TestScopeFlags_HandsCallbacksTheDaemonAddress(t *testing.T) {
	for host, want := range map[string]string{
		"unix:///tmp/crowbar-abc.sock": "--project=p1 --workspace=w1 --home=/Users/x/.crowbar --host=unix:///tmp/crowbar-abc.sock",
		"tcp://127.0.0.1:3737":         "--project=p1 --workspace=w1 --home=/Users/x/.crowbar --host=tcp://127.0.0.1:3737",
	} {
		c := model.TemplateCtx{ProjectID: "p1", WorkspaceID: "w1", CrowbarHome: "/Users/x/.crowbar", DaemonHost: host}
		if got := c.ScopeFlags(); got != want {
			t.Fatalf("ScopeFlags() = %q, want %q", got, want)
		}
		if got := c.Replacer().Replace("{daemon_host}"); got != host {
			t.Fatalf("{daemon_host} = %q, want %q", got, host)
		}
	}
}

func TestScopeFlags_QuotesADaemonSocketWithASpace(t *testing.T) {
	c := model.TemplateCtx{ProjectID: "p1", WorkspaceID: "w1", DaemonHost: "unix:///tmp/a b.sock"}
	got := c.ScopeFlags()
	want := "--project=p1 --workspace=w1 --host='unix:///tmp/a b.sock'"
	if got != want {
		t.Fatalf("ScopeFlags() = %q, want %q", got, want)
	}
}

func TestRelayVars_RenderTheBindingsIdentityAndTokenFile(t *testing.T) {
	c := model.TemplateCtx{
		RelayID: "R1", RelayDir: "/crow/chats/c1/relay", RelayToken: "TOK",
		Segid: "runner-1", Tmp: "/crow/runners/runner-1", WorkspaceID: "w1", ProjectID: "p1", RepoID: "r1",
	}
	r := c.Replacer()

	if got := r.Replace("{relay_id}"); got != "R1" {
		t.Fatalf("{relay_id} = %q", got)
	}
	if got := r.Replace("{relay_token_file}"); got != "/crow/chats/c1/relay/R1.token" {
		t.Fatalf("{relay_token_file} = %q", got)
	}
	if got := r.Replace("{relay_token}"); got != "TOK" {
		t.Fatalf("{relay_token} = %q", got)
	}
	if got := (model.TemplateCtx{RelayDir: "/d"}).RelayTokenFile(); got != "" {
		t.Fatalf("a spawn with no relay id names no token file, got %q", got)
	}
}

func TestScopeFlags_OmitsHomeWhenEmpty(t *testing.T) {
	c := model.TemplateCtx{ProjectID: "p1", WorkspaceID: "w1"}
	got := c.ScopeFlags()
	want := "--project=p1 --workspace=w1"
	if got != want {
		t.Fatalf("ScopeFlags() = %q, want %q", got, want)
	}
}

func TestReplacer_ExpandsCrowbarHome(t *testing.T) {
	c := model.TemplateCtx{CrowbarHome: "/tmp/home"}
	got := c.Replacer().Replace("{crowbar_home}")
	if got != "/tmp/home" {
		t.Fatalf("{crowbar_home} expanded to %q, want %q", got, "/tmp/home")
	}
}

func TestHookCommandValues_SurviveAShell(t *testing.T) {
	c := model.TemplateCtx{
		ProjectID: "p1", WorkspaceID: "w1",
		CrowbarHome: "/Users/Jo Smith/.crowbar", CrowbarBin: "/Users/Jo Smith/.crowbar/bin/crowbar",
	}
	got := c.Replacer().Replace("{scope_flags}")
	want := "--project=p1 --workspace=w1 --home='/Users/Jo Smith/.crowbar'"
	if got != want {
		t.Fatalf("scope flags = %q, want %q", got, want)
	}
	if raw := c.Replacer().Replace("{crowbar}"); raw != c.CrowbarBin {
		t.Fatalf("{crowbar} is an argv/config value, not shell: got %q", raw)
	}
}

func TestHookURL_ScopesToTheRunnerLikeTheRelayDid(t *testing.T) {
	base := model.TemplateCtx{
		HookBase: "http://127.0.0.1:4242", ProjectID: "p1", Segid: "seg-1", Provider: "claude",
	}

	repo := base
	repo.RepoID = "r1"
	if got, want := repo.HookURL(), "http://127.0.0.1:4242/v0/projects/p1/repos/r1/chats/runners/seg-1/hooks/claude"; got != want {
		t.Fatalf("HookURL() = %q, want %q", got, want)
	}
	if got, want := base.HookURL(), "http://127.0.0.1:4242/v0/projects/p1/home/chats/runners/seg-1/hooks/claude"; got != want {
		t.Fatalf("HookURL() for a project home = %q, want %q", got, want)
	}
	if got := (model.TemplateCtx{ProjectID: "p1"}).HookURL(); got != "" {
		t.Fatalf("HookURL() with no hook server = %q, want empty", got)
	}
}

func TestReplacer_ExpandsTheHookURL(t *testing.T) {
	c := model.TemplateCtx{HookBase: "http://127.0.0.1:1", ProjectID: "p", RepoID: "r", Segid: "s", Provider: "codex"}
	got := c.Replacer().Replace("{hook_url}/tool_pre")
	want := "http://127.0.0.1:1/v0/projects/p/repos/r/chats/runners/s/hooks/codex/tool_pre"
	if got != want {
		t.Fatalf("{hook_url} expanded to %q, want %q", got, want)
	}
}

func TestHookCurl_ReadsItsCredentialFromAFileNotArgv(t *testing.T) {
	c := model.TemplateCtx{Tmp: "/var/folders/Jo Smith/T/run-1", RunnerToken: "secret-token"}
	got := c.Replacer().Replace("{hook_curl}")
	want := "curl --fail --silent --show-error --config '/var/folders/Jo Smith/T/run-1/hook.curl'"
	if got != want {
		t.Fatalf("{hook_curl} expanded to %q, want %q", got, want)
	}
	if strings.Contains(got, "secret-token") {
		t.Fatal("the runner token must not appear on the command line")
	}
}

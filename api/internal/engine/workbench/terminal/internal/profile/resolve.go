package profile

import "os"

const (
	shellEnv      = "SHELL"
	fallbackShell = "/bin/sh"
)

func Resolve(
	p Profile,
	workspaceDir string,
) Resolved {
	return Resolved{
		Shell:   shell(p),
		CWD:     cwd(p, workspaceDir),
		Startup: p.StartupCommands,
	}
}

func shell(p Profile) string {
	if p.Shell != "" {
		return p.Shell
	}
	if sh := os.Getenv(shellEnv); sh != "" {
		return sh
	}
	return fallbackShell
}

func cwd(
	p Profile,
	workspaceDir string,
) string {
	if p.StartupDirectory != "" {
		return p.StartupDirectory
	}
	return workspaceDir
}

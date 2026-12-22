package shell

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	corehome "github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/reap"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	envConfigHome  = "XDG_CONFIG_HOME"
	envDataHome    = "XDG_DATA_HOME"
	envCacheHome   = "XDG_CACHE_HOME"
	envStateHome   = "XDG_STATE_HOME"
	envRuntimeDir  = "XDG_RUNTIME_DIR"
	envTempDir     = "TMPDIR"
	envShell       = "SHELL"
	envLang        = "LANG"
	envGitNoSystem = "GIT_CONFIG_NOSYSTEM"
	envPageConsole = "CROWBAR_PAGE_CONSOLE"
	envEmulatedGPU = "ZED_ALLOW_EMULATED_GPU"

	posixShell  = "/bin/sh"
	appLocale   = "C.UTF-8"
	enabled     = "1"
	runtimeName = "run"
	tempName    = "tmp"
)

func systemDirs() []string {
	return []string{"/usr/bin", "/bin"}
}

func makePrivateDirs(
	home sandbox.Home,
) error {
	for _, dir := range []string{runtimeDir(home), tempDir(home)} {
		if err := os.MkdirAll(dir, sandbox.DirMode); err != nil {
			return fmt.Errorf("make sandbox dir %s: %w", dir, err)
		}
	}
	return nil
}

func runtimeDir(
	home sandbox.Home,
) string {
	return filepath.Join(filepath.Dir(home.Root), runtimeName)
}

func tempDir(
	home sandbox.Home,
) string {
	return filepath.Join(filepath.Dir(home.Root), tempName)
}

func isolation(
	home sandbox.Home,
) map[string]string {
	return map[string]string{
		sandbox.EnvPath:         appPath(provider.FakesDir()),
		corehome.EnvVar:         home.Crowbar,
		envConfigHome:           filepath.Join(home.Root, ".config"),
		envDataHome:             filepath.Join(home.Root, ".local", "share"),
		envCacheHome:            filepath.Join(home.Root, ".cache"),
		envStateHome:            filepath.Join(home.Root, ".local", "state"),
		envRuntimeDir:           runtimeDir(home),
		envTempDir:              tempDir(home),
		envShell:                posixShell,
		envLang:                 appLocale,
		envGitNoSystem:          enabled,
		sandbox.EnvClaudeConfig: filepath.Join(home.Root, ".claude"),
		envPageConsole:          enabled,
		envEmulatedGPU:          enabled,
	}
}

func appPath(
	fakes string,
) string {
	dirs := systemDirs()
	if fakes != "" {
		dirs = append([]string{fakes}, dirs...)
	}
	return strings.Join(dirs, string(filepath.ListSeparator))
}

func helperEnvironment(
	home sandbox.Home,
	tag string,
) []string {
	extra := isolation(home)
	extra[reap.EnvReapTag] = tag
	return home.Env(extra)
}

func environment(
	config Config,
	home sandbox.Home,
	session map[string]string,
	launch map[string]string,
) []string {
	extra := isolation(home)
	maps.Copy(extra, launch)
	extra[envSocket] = socketPath(home)
	for key, value := range session {
		if value != "" {
			extra[key] = value
		}
	}
	for key, value := range map[string]string{
		envAPIBinary: config.APIBinary,
		envPanesDir:  config.PanesDir,
	} {
		if value != "" {
			extra[key] = value
		}
	}
	maps.Copy(extra, config.Env)
	return home.Env(extra)
}

func socketPath(
	home sandbox.Home,
) string {
	return filepath.Join(home.Logs, socketFileName)
}

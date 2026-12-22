package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

const (
	DirMode      = 0o700
	LaunchDir    = "/"
	homeDirName  = "home"
	logsDirName  = "logs"
	envHome      = "HOME"
	envShell     = "SHELL"
	EnvPath      = "PATH"
	EnvFakes     = "CROWBAR_FLOWS_FAKES"
	envPairFmt   = "%s=%s"
	LogFileName  = "engine.log"
	pathsCommand = "paths"
	tlsDirName   = "tls"
	tlsCertName  = "cert.pem"

	gitConfigName = ".gitconfig"
	gitConfigBody = "[user]\n\tname = Flows\n\temail = flows@example.invalid\n"
	gitConfigMode = 0o600

	shellDirName = "shell"
	shellName    = "sh"
	shellMode    = 0o700
	shellBody    = "#!/bin/sh\n" +
		"while [ \"$1\" = -l ] || [ \"$1\" = --login ]; do shift; done\n" +
		"unset ENV BASH_ENV\n" +
		"exec /bin/sh \"$@\"\n"
)

var ErrNoCrowbarHome = errors.New("new home: paths reported no home")

type Home struct {
	Root    string
	Logs    string
	Crowbar string
	Shell   string
}

func NewHome(
	ctx context.Context,
	parent string,
	binary string,
) (
	home Home,
	err error,
) {
	home = Home{
		Root:  filepath.Join(parent, homeDirName),
		Logs:  filepath.Join(parent, logsDirName),
		Shell: filepath.Join(parent, shellDirName, shellName),
	}
	for _, dir := range []string{home.Root, home.Logs, filepath.Dir(home.Shell)} {
		if err = os.MkdirAll(dir, DirMode); err != nil {
			return Home{}, fmt.Errorf("new home: create %s: %w", dir, err)
		}
	}
	if err = writeGitConfig(home.Root); err != nil {
		return Home{}, err
	}
	if err = writeShell(home.Shell); err != nil {
		return Home{}, err
	}
	if home.Crowbar, err = resolveCrowbar(ctx, binary, home); err != nil {
		return Home{}, err
	}
	return home, nil
}

func resolveCrowbar(
	ctx context.Context,
	binary string,
	home Home,
) (
	dir string,
	err error,
) {
	cmd := exec.CommandContext(ctx, binary, pathsCommand)
	cmd.Dir = LaunchDir
	cmd.Env = home.Env(nil)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("new home: %s %s: %w", binary, pathsCommand, err)
	}
	var report struct {
		Home string `json:"home"`
	}
	if err = json.Unmarshal(output, &report); err != nil {
		return "", fmt.Errorf("new home: decode %s: %w", pathsCommand, err)
	}
	if report.Home == "" {
		return "", ErrNoCrowbarHome
	}
	return report.Home, nil
}

func writeGitConfig(
	root string,
) (
	err error,
) {
	path := filepath.Join(root, gitConfigName)
	if err = os.WriteFile(path, []byte(gitConfigBody), gitConfigMode); err != nil {
		return fmt.Errorf("new home: write %s: %w", path, err)
	}
	return nil
}

func writeShell(
	path string,
) (
	err error,
) {
	if err = os.WriteFile(path, []byte(shellBody), shellMode); err != nil {
		return fmt.Errorf("new home: write %s: %w", path, err)
	}
	return nil
}

func (h Home) TLSCert() string {
	return filepath.Join(h.Crowbar, tlsDirName, tlsCertName)
}

func (h Home) LogPath() string {
	return filepath.Join(h.Logs, LogFileName)
}

func (h Home) Env(
	extra map[string]string,
) (
	env []string,
) {
	pairs := map[string]string{
		envHome: h.Root,
		EnvPath: ProviderPath(),
	}
	if h.Shell != "" {
		pairs[envShell] = h.Shell
	}
	maps.Copy(pairs, extra)
	for _, key := range slices.Sorted(maps.Keys(pairs)) {
		env = append(env, fmt.Sprintf(envPairFmt, key, pairs[key]))
	}
	return env
}

func ProviderPath() string {
	path := os.Getenv(EnvPath)
	fakes := os.Getenv(EnvFakes)
	if fakes == "" {
		return path
	}
	return fakes + string(filepath.ListSeparator) + path
}

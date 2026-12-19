package engine

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"

	corehome "github.com/char2cs/crowbar/api/internal/core/home"
)

const (
	dirMode     = 0o700
	homeDirName = "home"
	logsDirName = "logs"
	envHome     = "HOME"
	EnvPath     = "PATH"
	envFakes    = "CROWBAR_FLOWS_FAKES"
	envPairFmt  = "%s=%s"
	logFileName = "engine.log"

	gitConfigName = ".gitconfig"
	gitConfigBody = "[user]\n\tname = Flows\n\temail = flows@example.invalid\n"
	gitConfigMode = 0o600
)

type Home struct {
	Root string
	Logs string
}

func NewHome(
	parent string,
) (
	home Home,
	err error,
) {
	home = Home{
		Root: filepath.Join(parent, homeDirName),
		Logs: filepath.Join(parent, logsDirName),
	}
	for _, dir := range []string{home.Root, home.Logs} {
		if err = os.MkdirAll(dir, dirMode); err != nil {
			return Home{}, fmt.Errorf("new home: create %s: %w", dir, err)
		}
	}
	if err = writeGitConfig(home.Root); err != nil {
		return Home{}, err
	}
	return home, nil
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

func CrowbarDirIn(
	root string,
) string {
	return corehome.DefaultRootIn(root)
}

func (h Home) LogPath() string {
	return filepath.Join(h.Logs, logFileName)
}

func (h Home) Env(
	extra map[string]string,
) (
	env []string,
) {
	pairs := map[string]string{
		envHome: h.Root,
		EnvPath: providerPath(),
	}
	maps.Copy(pairs, extra)
	for _, key := range slices.Sorted(maps.Keys(pairs)) {
		env = append(env, fmt.Sprintf(envPairFmt, key, pairs[key]))
	}
	return env
}

func providerPath() string {
	path := os.Getenv(EnvPath)
	fakes := os.Getenv(envFakes)
	if fakes == "" {
		return path
	}
	return fakes + string(filepath.ListSeparator) + path
}

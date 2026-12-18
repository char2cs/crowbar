package fixture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/fake/forge/internal/invocation"
)

const (
	envFixtures       = "FAKE_FORGE_DIR"
	defaultFixtureDir = "fixtures/forge"
	signedOutSuffix   = ".signed-out"
)

type Fixtures struct {
	dir string
}

func OpenFixtures(env invocation.Environment) Fixtures {
	named, set := env.Lookup(envFixtures)
	if set && named != "" {
		return Fixtures{dir: named}
	}
	return Fixtures{dir: filepath.Join(env.Home, defaultFixtureDir)}
}

func (f Fixtures) SignedOut(name string) bool {
	_, err := os.Stat(filepath.Join(f.dir, name+signedOutSuffix))
	return err == nil
}

func (f Fixtures) Load(
	file string,
	into any,
) (
	err error,
) {
	content, err := os.ReadFile(filepath.Clean(filepath.Join(f.dir, file)))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("load fixture %s: %w", file, err)
	}
	if err = json.Unmarshal(content, into); err != nil {
		return fmt.Errorf("load fixture %s: %w", file, err)
	}
	return nil
}

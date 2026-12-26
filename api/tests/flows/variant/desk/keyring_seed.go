package desk

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	PairedHostID = "paired-before-update"
	keyringSeed  = "keyring-seed.json"
	seedMode     = 0o600
)

func SeedKeyring(
	home sandbox.Home,
	value string,
) error {
	if err := os.WriteFile(filepath.Join(home.Logs, keyringSeed), []byte(value), seedMode); err != nil {
		return fmt.Errorf("seed keyring: %w", err)
	}
	return nil
}

func KeyringSeed(
	home sandbox.Home,
) (
	value string,
	err error,
) {
	body, err := os.ReadFile(filepath.Join(home.Logs, keyringSeed))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read keyring seed: %w", err)
	}
	return string(body), nil
}

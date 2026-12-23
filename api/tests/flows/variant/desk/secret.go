package desk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const (
	secretsFile = "keyring-seed.json"
	secretsMode = 0o600
)

type Secret struct {
	Service string `json:"service"`
	Account string `json:"account"`
	Value   string `json:"value"`
}

func AddSecret(
	home sandbox.Home,
	secret Secret,
) error {
	kept, err := Secrets(home)
	if err != nil {
		return err
	}
	body, err := json.Marshal(append(kept, secret))
	if err != nil {
		return fmt.Errorf("add secret: %w", err)
	}
	if err = os.WriteFile(filepath.Join(home.Logs, secretsFile), body, secretsMode); err != nil {
		return fmt.Errorf("add secret: %w", err)
	}
	return nil
}

func Secrets(
	home sandbox.Home,
) (
	secrets []Secret,
	err error,
) {
	body, err := os.ReadFile(filepath.Join(home.Logs, secretsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read secrets: %w", err)
	}
	if err = json.Unmarshal(body, &secrets); err != nil {
		return nil, fmt.Errorf("read secrets: %w", err)
	}
	return secrets, nil
}

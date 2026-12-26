package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
)

const (
	secretService     = "crowbar-desktop"
	secretAccount     = desk.PairedHostID
	secretTarget      = "default"
	secretApplication = "rust-keyring"
	keyringPassword   = "throwaway\n"
	keyringLogPattern = "keyring-*.log"
	busAddressPrefix  = "DBUS_SESSION_BUS_ADDRESS="
)

var errKeyringSaid = errors.New("keyring stderr: ")

func UnlockKeyring(
	ctx context.Context,
	binary string,
	bus string,
	env []string,
) (
	err error,
) {
	said, err := os.CreateTemp("", keyringLogPattern)
	if err != nil {
		return fmt.Errorf("unlock keyring: %w", err)
	}
	defer func() { err = errors.Join(err, said.Close(), os.Remove(said.Name())) }()
	cmd := exec.CommandContext(ctx, binary, "--daemonize", "--unlock", "--components=secrets")
	cmd.Env = append(slices.Clone(env), busAddressPrefix+bus)
	cmd.Stdin = strings.NewReader(keyringPassword)
	cmd.Stderr = said
	if runErr := cmd.Run(); runErr != nil {
		written, readErr := os.ReadFile(filepath.Clean(said.Name()))
		return errors.Join(fmt.Errorf("unlock keyring: %w", runErr), fmt.Errorf("%w%s", errKeyringSaid, written), readErr)
	}
	return nil
}

func StoreSecret(
	ctx context.Context,
	tool string,
	bus string,
	env []string,
	value string,
) error {
	cmd := exec.CommandContext(ctx, tool, "store", "--label="+secretAccount+"@"+secretService,
		"service", secretService, "username", secretAccount, "target", secretTarget, "application", secretApplication)
	cmd.Env = append(slices.Clone(env), busAddressPrefix+bus)
	cmd.Stdin = strings.NewReader(value)
	if said, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("store secret: %w: %s", err, said)
	}
	return nil
}

package exitcheck

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func ExitOf(
	t *testing.T,
	script string,
) error {
	t.Helper()
	shell := exec.CommandContext(context.Background(), "sh")
	shell.Stdin = strings.NewReader(script)
	err := shell.Run()
	var exit *exec.ExitError
	require.ErrorAs(t, err, &exit)
	return err
}

func SigkillExit(
	t *testing.T,
) error {
	t.Helper()
	return ExitOf(t, "kill -9 $$")
}

func PlainExit(
	t *testing.T,
) error {
	t.Helper()
	return ExitOf(t, "exit 3")
}

func NoError(
	*testing.T,
) error {
	return nil
}

package crowbar

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func ShortDir(
	t *testing.T,
) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "ek")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir)) })
	return dir
}

func RequireDispatch(
	t require.TestingT,
) {
	require.NotEmpty(t, os.Getenv(dispatchEnv), "Config re-executes the test binary: the package TestMain must call crowbar.Main")
}

func Config(
	t *testing.T,
) config.Config {
	t.Helper()
	RequireDispatch(t)
	self, err := os.Executable()
	require.NoError(t, err)
	binary := filepath.Join(ShortDir(t), "crowbar")
	body := fmt.Sprintf("#!/bin/sh\n%s GOCOVERDIR=%q TMPDIR=%q exec %q \"$@\"\n", PromptExit, flag.Lookup("test.gocoverdir").Value.String(), os.TempDir(), self)
	require.NoError(t, os.WriteFile(binary, []byte(body), scriptMode))
	return config.Config{Binary: binary, Package: "sample-1.0.0.crowbar-ext", HomeEnv: HomeEnvName}
}

func OpenSession(
	t *testing.T,
) (
	ctx context.Context,
	sess *session.Session,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), TestWindow)
	t.Cleanup(cancel)
	sess, err := session.Open(ctx, Config(t), ShortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close(context.WithoutCancel(ctx))) })
	return ctx, sess
}

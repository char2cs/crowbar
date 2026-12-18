package fakedaemon

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/flags"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/persist"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
)

const (
	fakeReadHeaderTimeout = time.Second
	fakeSocketFmt         = "kw-%d"
	fakeReadyFmt          = "crowbar: ready address=unix://%s\n"
)

func Serve(
	script string,
) error {
	behaviour, err := flags.Parse(script)
	if err != nil {
		return err
	}
	store, err := persist.Load(behaviour)
	if err != nil {
		return err
	}
	if err = store.MigrateBoot(); err != nil {
		return err
	}
	block := make(chan os.Signal, 1)
	signal.Notify(block, syscall.SIGTERM)
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(os.TempDir(), fmt.Sprintf(fakeSocketFmt, os.Getpid())))
	if err != nil {
		return fmt.Errorf("serve: listen: %w", err)
	}
	daemon := &serving.Daemon{Behaviour: behaviour, Store: store}
	server := &http.Server{Handler: routes(daemon), ReadHeaderTimeout: fakeReadHeaderTimeout}
	served := make(chan error, 1)
	go func() { served <- server.Serve(listener) }()
	fmt.Printf(fakeReadyFmt, listener.Addr().String())
	select {
	case err = <-served:
		return fmt.Errorf("serve: %w", err)
	case <-block:
	}
	if err = server.Close(); err != nil {
		return fmt.Errorf("serve: close: %w", err)
	}
	if err = <-served; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}

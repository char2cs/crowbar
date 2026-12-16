package killwrite_test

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
)

const (
	fakeReadHeaderTimeout = time.Second
	fakeSocketFmt         = "kw-%d"
	fakeReadyFmt          = "crowbar: ready address=unix://%s\n"
)

func serveFake(
	script string,
) error {
	behaviour, err := parseBehaviour(script)
	if err != nil {
		return err
	}
	store, err := loadStore(behaviour)
	if err != nil {
		return err
	}
	if err = store.migrateBoot(); err != nil {
		return err
	}
	block := make(chan os.Signal, 1)
	signal.Notify(block, syscall.SIGTERM)
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(os.TempDir(), fmt.Sprintf(fakeSocketFmt, os.Getpid())))
	if err != nil {
		return fmt.Errorf("serve: listen: %w", err)
	}
	daemon := &fakeDaemon{behaviour: behaviour, store: store}
	server := &http.Server{Handler: daemon.routes(), ReadHeaderTimeout: fakeReadHeaderTimeout}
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

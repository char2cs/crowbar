package fakedaemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func Serve(flags []string) {
	block := make(chan os.Signal, 1)
	signal.Notify(block, syscall.SIGTERM)
	d := &daemon{flags: flags}
	if data, err := os.ReadFile(stateFile); err == nil {
		_ = json.Unmarshal(data, &d.state)
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", filepath.Join(os.TempDir(), fmt.Sprintf("kw-%d", os.Getpid())))
	if err != nil {
		syscall.Exit(6)
	}
	server := &http.Server{Handler: d.routes(), ReadHeaderTimeout: time.Second}
	go func() { _ = server.Serve(listener) }()
	fmt.Printf("crowbar: ready address=unix://%s\n", listener.Addr().String())
	<-block
	_ = server.Close()
	_ = os.Remove(listener.Addr().String())
}

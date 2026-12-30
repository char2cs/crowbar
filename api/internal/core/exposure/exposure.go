package exposure

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/char2cs/crowbar/api/internal/core/exposure/internal/network"
	"github.com/char2cs/crowbar/api/internal/core/gateway"
	"github.com/char2cs/crowbar/api/internal/core/tlsid"
)

const (
	DefaultAddress  = "0.0.0.0:3737"
	identityDirName = "tls"
	nameLookupLimit = 2 * time.Second
)

type Exposure struct {
	cfg Config

	mu       sync.Mutex
	identity *tlsid.Identity
	saved    choice
	srv      *http.Server
	streams  *network.Streams
	ln       net.Listener
	openAddr string
	lastErr  string
	serving  sync.WaitGroup
}

func New(
	cfg Config,
) *Exposure {
	return &Exposure{cfg: cfg}
}

func NetListen(
	addr string,
	id *tlsid.Identity,
) (
	net.Listener,
	error,
) {
	ln, err := gateway.NewTCP(addr, id)
	if err != nil {
		return nil, fmt.Errorf("exposure: listen: %w", err)
	}
	return ln, nil
}

func (e *Exposure) Start(
	bootAddress string,
) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.saved = e.loadSaved()
	address, open := e.saved.Address, e.saved.Enabled
	if bootAddress != "" {
		address, open = strings.TrimPrefix(bootAddress, network.Scheme), true
	}
	if !open {
		return nil
	}
	err := e.open(address)
	if err == nil {
		return nil
	}
	e.lastErr = err.Error()
	if bootAddress != "" {
		return err
	}
	slog.Warn("exposure: could not open the device listener", "component", "exposure", "address", address, "err", err)
	return nil
}

func (e *Exposure) loadSaved() (
	saved choice,
) {
	saved, err := load(e.cfg.Root)
	if err == nil && saved.Enabled {
		err = validate(saved.Address)
	}
	if err == nil {
		return saved
	}
	e.lastErr = err.Error()
	slog.Warn("exposure: saved choice unusable", "component", "exposure", "err", err)
	return choice{Address: DefaultAddress}
}

func (e *Exposure) Enable(
	address string,
) (
	Status,
	error,
) {
	st, err := e.enable(address)
	return e.named(st), err
}

func (e *Exposure) enable(
	address string,
) (
	Status,
	error,
) {
	if err := validate(address); err != nil {
		return e.numbered(), err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	previous := e.openAddr
	e.closeLocked()
	if err := e.open(address); err != nil {
		return e.restoreLocked(previous, err)
	}
	next := choice{Enabled: true, Address: address}
	if err := save(e.cfg.Root, next); err != nil {
		return e.restoreLocked(previous, err)
	}
	e.saved = next
	return e.statusLocked(), nil
}

func (e *Exposure) restoreLocked(
	previous string,
	cause error,
) (
	Status,
	error,
) {
	e.closeLocked()
	wasOpen := previous != ""
	if wasOpen && e.open(previous) != nil {
		e.saved.Enabled = false
		if err := save(e.cfg.Root, e.saved); err != nil {
			slog.Warn("exposure: save after failed switch", "component", "exposure", "err", err)
		}
	}
	e.lastErr = cause.Error()
	return e.statusLocked(), cause
}

func (e *Exposure) Disable() (
	Status,
	error,
) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closeLocked()
	e.saved.Enabled = false
	if e.saved.Address == "" {
		e.saved.Address = DefaultAddress
	}
	if err := save(e.cfg.Root, e.saved); err != nil {
		return e.statusLocked(), err
	}
	return e.statusLocked(), nil
}

func (e *Exposure) Status() Status {
	return e.named(e.numbered())
}

func (e *Exposure) numbered() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusLocked()
}

func (e *Exposure) named(
	st Status,
) Status {
	st.Reachable = network.WithLocalName(st.Bound, st.Reachable, e.localName)
	return st
}

func (e *Exposure) localName() string {
	ctx, cancel := context.WithTimeout(context.Background(), nameLookupLimit)
	defer cancel()
	return e.cfg.LocalName(ctx)
}

func (e *Exposure) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closeLocked()
}

func (e *Exposure) statusLocked() (
	st Status,
) {
	st = Status{Address: e.saved.Address, Error: e.lastErr}
	if st.Address == "" {
		st.Address = DefaultAddress
	}
	id, err := e.identityLocked()
	if err != nil {
		st.Error = err.Error()
	}
	if err == nil {
		st.Fingerprint, st.Digest = id.Fingerprint, id.Digest
	}
	if e.ln == nil {
		return st
	}
	st.Enabled = true
	st.Address = e.openAddr
	st.Bound = e.ln.Addr().String()
	st.Reachable = network.Reachable(st.Bound, e.cfg.Interfaces)
	return st
}

func (e *Exposure) identityLocked() (
	*tlsid.Identity,
	error,
) {
	if e.identity != nil {
		return e.identity, nil
	}
	id, err := tlsid.Load(filepath.Join(e.cfg.Root, identityDirName))
	if err != nil {
		return nil, fmt.Errorf("exposure: identity: %w", err)
	}
	e.identity = id
	return id, nil
}

func (e *Exposure) open(
	address string,
) error {
	id, err := e.identityLocked()
	if err != nil {
		return err
	}
	ln, err := e.cfg.Listen(network.Scheme+address, id)
	if errors.Is(err, syscall.EADDRINUSE) {
		slog.Warn("exposure: port in use", "component", "exposure", "address", address, "err", err)
		return ErrPortInUse
	}
	if err != nil {
		return err
	}
	srv := e.cfg.NewServer()
	streams := &network.Streams{}
	streams.Watch(srv)
	e.srv, e.streams, e.ln, e.openAddr, e.lastErr = srv, streams, ln, address, ""
	e.serving.Go(func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Warn("exposure: serve ended", "component", "exposure", "err", err)
		}
	})
	return nil
}

func (e *Exposure) closeLocked() {
	if e.srv == nil {
		return
	}
	if err := e.srv.Close(); err != nil {
		slog.Warn("exposure: close", "component", "exposure", "err", err)
	}
	e.streams.CloseAll()
	e.serving.Wait()
	e.srv, e.streams, e.ln, e.openAddr = nil, nil, nil, ""
}

package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/websocket"
)

const (
	unixScheme   = "unix://"
	httpScheme   = "http://"
	httpsScheme  = "https://"
	unixNetwork  = "unix"
	unixBase     = "http://crowbar.local"
	wsHTTPPrefix = "http"
	wsPrefix     = "ws"
)

var errNoCertificate = errors.New("client: https endpoint needs a pinned certificate")

var ErrUnsupportedAddress = errors.New("client: address must be unix://, http:// or https://")

type Endpoint struct {
	socket   string
	base     string
	secure   bool
	certFile string
}

func NewEndpoint(
	address string,
) (
	endpoint Endpoint,
	err error,
) {
	if socket, isUnix := strings.CutPrefix(address, unixScheme); isUnix && socket != "" {
		return Endpoint{socket: socket, base: unixBase}, nil
	}
	if strings.HasPrefix(address, httpScheme) {
		return Endpoint{base: strings.TrimSuffix(address, "/")}, nil
	}
	if strings.HasPrefix(address, httpsScheme) {
		return Endpoint{base: strings.TrimSuffix(address, "/"), secure: true}, nil
	}
	return Endpoint{}, fmt.Errorf("new endpoint: %q: %w", address, ErrUnsupportedAddress)
}

func (e Endpoint) Pinned(
	certFile string,
) Endpoint {
	e.certFile = certFile
	return e
}

func (e Endpoint) trustedRoots() (
	pool *x509.CertPool,
	err error,
) {
	if e.certFile == "" {
		return nil, fmt.Errorf("pin certificate: %s: %w", e.base, errNoCertificate)
	}
	handle, err := os.OpenInRoot(filepath.Dir(e.certFile), filepath.Base(e.certFile))
	if err != nil {
		return nil, fmt.Errorf("pin certificate: %s: %w", e.certFile, err)
	}
	pem, readErr := io.ReadAll(handle)
	if err = errors.Join(readErr, handle.Close()); err != nil {
		return nil, fmt.Errorf("pin certificate: %s: %w", e.certFile, err)
	}
	pool = x509.NewCertPool()
	pool.AppendCertsFromPEM(pem)
	return pool, nil
}

func IsUnixAddress(
	address string,
) bool {
	return strings.HasPrefix(address, unixScheme)
}

func (e Endpoint) IsUnix() bool {
	return e.socket != ""
}

func (e Endpoint) HTTPClient() *http.Client {
	transport := &http.Transport{DialContext: e.dial}
	if e.secure {
		e.pinTLS(transport)
	}
	return &http.Client{Transport: transport}
}

func (e Endpoint) pinTLS(
	transport *http.Transport,
) {
	roots, err := e.trustedRoots()
	if err != nil {
		transport.DialTLSContext = refuseDial(err)
		return
	}
	transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13}
}

func refuseDial(
	err error,
) func(context.Context, string, string) (net.Conn, error) {
	return func(
		context.Context,
		string,
		string,
	) (
		net.Conn,
		error,
	) {
		return nil, err
	}
}

func (e Endpoint) Dialer() *websocket.Dialer {
	return &websocket.Dialer{NetDialContext: e.dial}
}

func (e Endpoint) URL(
	path string,
) string {
	return e.base + path
}

func (e Endpoint) WebSocketURL(
	path string,
) string {
	return wsPrefix + strings.TrimPrefix(e.base, wsHTTPPrefix) + path
}

func (e Endpoint) dial(
	ctx context.Context,
	network string,
	address string,
) (
	conn net.Conn,
	err error,
) {
	dialer := &net.Dialer{}
	if e.socket != "" {
		return dialer.DialContext(ctx, unixNetwork, e.socket)
	}
	return dialer.DialContext(ctx, network, address)
}

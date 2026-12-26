package proxy_test

import (
	"context"
	"io"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/fault/proxy"

	"github.com/stretchr/testify/require"
)

const ioGuard = 10 * time.Second

func echoConns(
	listener net.Listener,
) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go echo(conn)
	}
}

func echo(
	conn net.Conn,
) {
	_, copyErr := io.Copy(conn, conn)
	closeErr := conn.Close()
	if copyErr != nil || closeErr != nil {
		return
	}
}

func startEcho(
	t *testing.T,
) string {
	t.Helper()
	var config net.ListenConfig
	listener, err := config.Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, listener.Close()) })
	go echoConns(listener)
	return listener.Addr().String()
}

func startUnixEcho(
	t *testing.T,
) string {
	t.Helper()
	socket := filepath.Join(testkit.ShortDir(t), "echo.sock")
	var config net.ListenConfig
	listener, err := config.Listen(context.Background(), "unix", socket)
	require.NoError(t, err)
	t.Cleanup(func() { _ = listener.Close() })
	go echoConns(listener)
	return "unix://" + socket
}

func dialProxy(
	t *testing.T,
	relay *proxy.Proxy,
) net.Conn {
	t.Helper()
	var dialer net.Dialer
	conn, err := dialer.DialContext(context.Background(), "tcp", relay.Address())
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	require.NoError(t, conn.SetDeadline(time.Now().Add(ioGuard)))
	return conn
}

func roundTrip(
	conn net.Conn,
) error {
	if _, err := conn.Write([]byte("ping")); err != nil {
		return err
	}
	buf := make([]byte, len("ping"))
	_, err := io.ReadFull(conn, buf)
	return err
}

func TestProxyCutAndRestore(t *testing.T) {
	ctx := context.Background()
	relay, err := proxy.StartProxy(ctx, startEcho(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, relay.Close()) })

	live := dialProxy(t, relay)
	require.NoError(t, roundTrip(live), "traffic flows before the cut")

	require.NoError(t, relay.Inject(ctx, ""))
	require.Error(t, roundTrip(live), "the open link is cut")
	require.Error(t, roundTrip(dialProxy(t, relay)), "new links are refused while cut")

	require.NoError(t, relay.Restore(ctx))
	require.NoError(t, roundTrip(dialProxy(t, relay)), "traffic flows after restore")
}

func TestProxyReachesAUnixSocketTarget(t *testing.T) {
	relay, err := proxy.StartProxy(context.Background(), startUnixEcho(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, relay.Close()) })

	require.NoError(t, roundTrip(dialProxy(t, relay)))
}

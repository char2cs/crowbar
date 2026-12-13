package sqlite

import (
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bareConn struct {
	driver.Conn
}

func (bareConn) Close() error {
	return nil
}

type bareDriver struct{}

func (bareDriver) Open(
	_ string,
) (
	driver.Conn,
	error,
) {
	return bareConn{}, nil
}

type failingDriver struct{}

var errOpen = errors.New("open failed")

func (failingDriver) Open(
	_ string,
) (
	driver.Conn,
	error,
) {
	return nil, errOpen
}

func TestHookConnector_Connect(
	t *testing.T,
) {
	tests := []struct {
		name    string
		driver  driver.Driver
		wantErr error
	}{
		{name: "a driver without the context interfaces is refused", driver: bareDriver{}, wantErr: errUnhookableConn},
		{name: "an open failure is wrapped", driver: failingDriver{}, wantErr: errOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			connectsWith(t, tt.driver, tt.wantErr)
		})
	}
}

func connectsWith(
	t *testing.T,
	drv driver.Driver,
	wantErr error,
) {
	t.Helper()
	connector := hookConnector{driver: drv, hook: func(string) {}}

	_, err := connector.Connect(t.Context())

	require.ErrorIs(t, err, wantErr)
	assert.Equal(t, drv, connector.Driver())
}

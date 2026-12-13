package sqlite

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
)

var errUnhookableConn = errors.New("sqlite: driver connection lacks the context interfaces")

type hookConnector struct {
	driver driver.Driver
	dsn    string
	hook   func(fact string)
}

func (h hookConnector) Connect(
	_ context.Context,
) (
	driver.Conn,
	error,
) {
	raw, err := h.driver.Open(h.dsn)
	if err != nil {
		return nil, fmt.Errorf("sqlite: connect: %w", err)
	}
	native, ok := raw.(nativeConn)
	if !ok {
		return nil, errors.Join(errUnhookableConn, raw.Close())
	}
	return &hookConn{nativeConn: native, hook: h.hook}, nil
}

func (h hookConnector) Driver() driver.Driver {
	return h.driver
}

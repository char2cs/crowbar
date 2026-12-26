package hook

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
)

var errUnhookableConn = errors.New("sqlite: driver connection lacks the context interfaces")

type connector struct {
	driver driver.Driver
	dsn    string
	hook   func(fact string)
}

func NewConnector(
	drv driver.Driver,
	dsn string,
	report func(fact string),
) driver.Connector {
	return connector{driver: drv, dsn: dsn, hook: report}
}

func (h connector) Connect(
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
	return &conn{nativeConn: native, hook: h.hook}, nil
}

func (h connector) Driver() driver.Driver {
	return h.driver
}

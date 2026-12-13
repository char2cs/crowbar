package sqlite

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"strings"
)

const outboxInsertPrefix = "INSERT INTO outbox"

type hookConn struct {
	nativeConn

	hook    func(fact string)
	inTx    bool
	pending []string
}

func (c *hookConn) BeginTx(
	ctx context.Context,
	opts driver.TxOptions,
) (
	driver.Tx,
	error,
) {
	tx, err := c.nativeConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	c.inTx = true
	return hookTx{Tx: tx, conn: c}, nil
}

func (c *hookConn) ExecContext(
	ctx context.Context,
	query string,
	args []driver.NamedValue,
) (
	driver.Result,
	error,
) {
	result, err := c.nativeConn.ExecContext(ctx, query, args)
	if err != nil || !strings.HasPrefix(query, outboxInsertPrefix) {
		return result, err
	}
	c.pending = append(c.pending, factName(args))
	if !c.inTx {
		c.report()
	}
	return result, nil
}

func (c *hookConn) report() {
	facts := c.pending
	c.pending = nil
	c.inTx = false
	for _, fact := range facts {
		c.hook(fact)
	}
}

func (c *hookConn) discard() {
	c.pending = nil
	c.inTx = false
}

func factName(
	args []driver.NamedValue,
) string {
	if len(args) == 0 {
		return ""
	}
	raw, ok := args[0].Value.([]byte)
	if !ok {
		return ""
	}
	var fact struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(raw, &fact); err != nil {
		return ""
	}
	return fact.Name
}

package hook

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"strings"
)

const outboxInsertPrefix = "INSERT INTO outbox"

type conn struct {
	nativeConn

	hook    func(fact string)
	inTx    bool
	pending []string
}

func (c *conn) BeginTx(
	ctx context.Context,
	opts driver.TxOptions,
) (
	driver.Tx,
	error,
) {
	begun, err := c.nativeConn.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	c.inTx = true
	return tx{Tx: begun, conn: c}, nil
}

func (c *conn) ExecContext(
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

func (c *conn) report() {
	facts := c.pending
	c.pending = nil
	c.inTx = false
	for _, fact := range facts {
		c.hook(fact)
	}
}

func (c *conn) discard() {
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

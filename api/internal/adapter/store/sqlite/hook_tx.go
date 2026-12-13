package sqlite

import "database/sql/driver"

type hookTx struct {
	driver.Tx

	conn *hookConn
}

func (t hookTx) Commit() error {
	if err := t.Tx.Commit(); err != nil {
		t.conn.discard()
		return err
	}
	t.conn.report()
	return nil
}

func (t hookTx) Rollback() error {
	t.conn.discard()
	return t.Tx.Rollback()
}

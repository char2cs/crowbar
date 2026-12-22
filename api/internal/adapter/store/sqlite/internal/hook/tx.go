package hook

import "database/sql/driver"

type tx struct {
	driver.Tx

	conn *conn
}

func (t tx) Commit() error {
	if err := t.Tx.Commit(); err != nil {
		t.conn.discard()
		return err
	}
	t.conn.report()
	return nil
}

func (t tx) Rollback() error {
	t.conn.discard()
	return t.Tx.Rollback()
}

package godb2

import (
	"context"
	"database/sql/driver"
)

// transaction implements the database/sql/driver.Tx interface.
type transaction struct {
	conn *conn
}

// Commit commits the transaction.
func (tx *transaction) Commit() error {
	tx.conn.mu.Lock()
	defer tx.conn.mu.Unlock()

	if tx.conn.closed {
		return driver.ErrBadConn
	}

	return tx.conn.protocol.CommitTransaction(context.Background())
}

// Rollback aborts the transaction.
func (tx *transaction) Rollback() error {
	tx.conn.mu.Lock()
	defer tx.conn.mu.Unlock()

	if tx.conn.closed {
		return driver.ErrBadConn
	}

	return tx.conn.protocol.RollbackTransaction(context.Background())
}

// Ensure transaction implements the Tx interface
var _ driver.Tx = (*transaction)(nil)

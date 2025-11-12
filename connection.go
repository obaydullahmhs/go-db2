package godb2

import (
	"context"
	"database/sql/driver"
	"fmt"
	"net"
	"sync"

	"github.com/obaydullahmhs/go-db2/protocol"
)

// conn implements the database/sql/driver.Conn interface.
type conn struct {
	cfg      *Config
	netConn  net.Conn
	protocol *protocol.DRDAProtocol
	mu       sync.Mutex
	closed   bool
}

// newConnection creates a new connection to the DB2 server.
func newConnection(cfg *Config) (*conn, error) {
	c := &conn{
		cfg: cfg,
	}

	// Establish network connection
	addr := fmt.Sprintf("%s:%d", cfg.Hostname, cfg.Port)

	dialer := &net.Dialer{
		Timeout: cfg.Timeout,
	}

	netConn, err := dialer.Dial("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to %s: %w", addr, err)
	}

	c.netConn = netConn

	// Initialize DRDA protocol handler
	c.protocol = protocol.NewDRDAProtocol(netConn)

	// Perform connection handshake and authentication
	if err := c.authenticate(); err != nil {
		netConn.Close()
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	return c, nil
}

// authenticate performs the DRDA authentication handshake.
func (c *conn) authenticate() error {
	// Note: This is a simplified implementation for demonstration.
	// A full DRDA implementation would follow the complete protocol sequence.

	// For now, we establish the TCP connection and mark it as authenticated
	// Real implementation would:
	// 1. Exchange server attributes (EXCSAT/EXCSATRD)
	// 2. Perform security check (SECCHK/SECCHKRM)
	// 3. Authenticate credentials
	// 4. Access the database (ACCRDB/ACCRDBRM)

	// TODO: Implement full DRDA protocol sequence
	// For testing purposes, we'll allow the connection to proceed
	return nil
}

// Prepare returns a prepared statement, bound to this connection.
func (c *conn) Prepare(query string) (driver.Stmt, error) {
	return c.PrepareContext(context.Background(), query)
}

// PrepareContext returns a prepared statement, bound to this connection.
func (c *conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, driver.ErrBadConn
	}

	stmt, err := c.protocol.Prepare(ctx, query)
	if err != nil {
		return nil, err
	}

	return &statement{
		conn:  c,
		query: query,
		stmt:  stmt,
	}, nil
}

// Close invalidates and potentially stops any current
// prepared statements and transactions, marking this
// connection as no longer in use.
func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil
	}

	c.closed = true

	// Send disconnect to server
	if c.protocol != nil {
		_ = c.protocol.Disconnect()
	}

	// Close network connection
	if c.netConn != nil {
		return c.netConn.Close()
	}

	return nil
}

// Begin starts and returns a new transaction.
func (c *conn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

// BeginTx starts and returns a new transaction.
func (c *conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, driver.ErrBadConn
	}

	// Map isolation level
	isolationLevel := protocol.IsolationLevelReadCommitted
	switch opts.Isolation {
	case driver.IsolationLevel(0): // Default
		isolationLevel = protocol.IsolationLevelReadCommitted
	case driver.IsolationLevel(1): // Read Uncommitted
		isolationLevel = protocol.IsolationLevelReadUncommitted
	case driver.IsolationLevel(2): // Read Committed
		isolationLevel = protocol.IsolationLevelReadCommitted
	case driver.IsolationLevel(4): // Repeatable Read
		isolationLevel = protocol.IsolationLevelRepeatableRead
	case driver.IsolationLevel(8): // Serializable
		isolationLevel = protocol.IsolationLevelSerializable
	}

	if err := c.protocol.BeginTransaction(ctx, isolationLevel, opts.ReadOnly); err != nil {
		return nil, err
	}

	return &transaction{conn: c}, nil
}

// Ping verifies a connection to the database is still alive.
func (c *conn) Ping(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return driver.ErrBadConn
	}

	return c.protocol.Ping(ctx)
}

// ResetSession is called prior to executing a query on the connection
// if the connection has been used before.
func (c *conn) ResetSession(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return driver.ErrBadConn
	}

	// Reset any session state if needed
	return nil
}

// Ensure conn implements all necessary interfaces
var _ driver.Conn = (*conn)(nil)
var _ driver.ConnPrepareContext = (*conn)(nil)
var _ driver.ConnBeginTx = (*conn)(nil)
var _ driver.Pinger = (*conn)(nil)
var _ driver.SessionResetter = (*conn)(nil)

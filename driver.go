// Package godb2 implements a pure Go database/sql driver for IBM DB2.
// This driver uses the DRDA protocol to communicate with DB2 servers
// without requiring any CGO dependencies.
package godb2

import (
	"database/sql"
	"database/sql/driver"
	"sync"
)

func init() {
	sql.Register("db2", &Driver{})
}

// Driver implements the database/sql/driver.Driver interface.
type Driver struct {
	mu          sync.Mutex
	connections map[*conn]struct{}
}

// Open returns a new connection to the database.
// The dsn is a connection string in the format:
// hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password
func (d *Driver) Open(dsn string) (driver.Conn, error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return nil, err
	}

	c, err := newConnection(cfg)
	if err != nil {
		return nil, err
	}

	d.mu.Lock()
	if d.connections == nil {
		d.connections = make(map[*conn]struct{})
	}
	d.connections[c] = struct{}{}
	d.mu.Unlock()

	return c, nil
}

// removeConnection removes a connection from the driver's tracking.
func (d *Driver) removeConnection(c *conn) {
	d.mu.Lock()
	delete(d.connections, c)
	d.mu.Unlock()
}

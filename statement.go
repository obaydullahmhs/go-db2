package godb2

import (
	"context"
	"database/sql/driver"

	"github.com/obaydullahmhs/go-db2/protocol"
)

// statement implements the database/sql/driver.Stmt interface.
type statement struct {
	conn  *conn
	query string
	stmt  *protocol.PreparedStatement
}

// Close closes the statement.
func (s *statement) Close() error {
	if s.stmt != nil {
		return s.stmt.Close()
	}
	return nil
}

// NumInput returns the number of placeholder parameters.
func (s *statement) NumInput() int {
	if s.stmt != nil {
		return s.stmt.NumParams()
	}
	return -1
}

// Exec executes a query that doesn't return rows.
func (s *statement) Exec(args []driver.Value) (driver.Result, error) {
	return s.ExecContext(context.Background(), valuesToNamedValues(args))
}

// ExecContext executes a query that doesn't return rows.
func (s *statement) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	s.conn.mu.Lock()
	defer s.conn.mu.Unlock()

	if s.conn.closed {
		return nil, driver.ErrBadConn
	}

	// Bind parameters
	if err := s.stmt.BindParameters(ctx, args); err != nil {
		return nil, err
	}

	// Execute statement
	rowsAffected, err := s.stmt.Execute(ctx)
	if err != nil {
		return nil, err
	}

	return &result{
		rowsAffected: rowsAffected,
	}, nil
}

// Query executes a query that may return rows.
func (s *statement) Query(args []driver.Value) (driver.Rows, error) {
	return s.QueryContext(context.Background(), valuesToNamedValues(args))
}

// QueryContext executes a query that may return rows.
func (s *statement) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	s.conn.mu.Lock()
	defer s.conn.mu.Unlock()

	if s.conn.closed {
		return nil, driver.ErrBadConn
	}

	// Bind parameters
	if err := s.stmt.BindParameters(ctx, args); err != nil {
		return nil, err
	}

	// Execute and get result set
	resultSet, err := s.stmt.ExecuteQuery(ctx)
	if err != nil {
		return nil, err
	}

	return &rows{
		resultSet: resultSet,
		stmt:      s.stmt,
	}, nil
}

// valuesToNamedValues converts []driver.Value to []driver.NamedValue
func valuesToNamedValues(args []driver.Value) []driver.NamedValue {
	namedValues := make([]driver.NamedValue, len(args))
	for i, v := range args {
		namedValues[i] = driver.NamedValue{
			Ordinal: i + 1,
			Value:   v,
		}
	}
	return namedValues
}

// Ensure statement implements all necessary interfaces
var _ driver.Stmt = (*statement)(nil)
var _ driver.StmtExecContext = (*statement)(nil)
var _ driver.StmtQueryContext = (*statement)(nil)

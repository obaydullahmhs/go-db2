package protocol

import (
	"context"
	"database/sql/driver"
	"fmt"
)

// MockProtocol provides a mock implementation for testing without a real DB2 server.
type MockProtocol struct {
	connected bool
	inTx      bool
	queries   []string
}

// NewMockProtocol creates a new mock protocol handler for testing.
func NewMockProtocol() *MockProtocol {
	return &MockProtocol{
		connected: false,
		inTx:      false,
		queries:   make([]string, 0),
	}
}

// ExchangeServerAttributes mock implementation.
func (m *MockProtocol) ExchangeServerAttributes() error {
	m.connected = true
	return nil
}

// SecurityExchange mock implementation.
func (m *MockProtocol) SecurityExchange() error {
	if !m.connected {
		return fmt.Errorf("not connected")
	}
	return nil
}

// Authenticate mock implementation.
func (m *MockProtocol) Authenticate(username, password string) error {
	if !m.connected {
		return fmt.Errorf("not connected")
	}
	if username == "" {
		return fmt.Errorf("username required")
	}
	return nil
}

// AccessDatabase mock implementation.
func (m *MockProtocol) AccessDatabase(database string) error {
	if !m.connected {
		return fmt.Errorf("not connected")
	}
	if database == "" {
		return fmt.Errorf("database required")
	}
	return nil
}

// Prepare mock implementation.
func (m *MockProtocol) Prepare(ctx context.Context, query string) (*PreparedStatement, error) {
	if !m.connected {
		return nil, fmt.Errorf("not connected")
	}

	m.queries = append(m.queries, query)

	return &PreparedStatement{
		protocol:   nil, // Mock doesn't need real protocol
		query:      query,
		parameters: make([]interface{}, 0),
		numParams:  0,
	}, nil
}

// BeginTransaction mock implementation.
func (m *MockProtocol) BeginTransaction(ctx context.Context, isolationLevel IsolationLevel, readOnly bool) error {
	if !m.connected {
		return fmt.Errorf("not connected")
	}
	if m.inTx {
		return fmt.Errorf("already in transaction")
	}
	m.inTx = true
	return nil
}

// CommitTransaction mock implementation.
func (m *MockProtocol) CommitTransaction(ctx context.Context) error {
	if !m.inTx {
		return fmt.Errorf("not in transaction")
	}
	m.inTx = false
	return nil
}

// RollbackTransaction mock implementation.
func (m *MockProtocol) RollbackTransaction(ctx context.Context) error {
	if !m.inTx {
		return fmt.Errorf("not in transaction")
	}
	m.inTx = false
	return nil
}

// Ping mock implementation.
func (m *MockProtocol) Ping(ctx context.Context) error {
	if !m.connected {
		return fmt.Errorf("not connected")
	}
	return nil
}

// Disconnect mock implementation.
func (m *MockProtocol) Disconnect() error {
	m.connected = false
	return nil
}

// GetQueries returns the list of queries executed (for testing).
func (m *MockProtocol) GetQueries() []string {
	return m.queries
}

// MockPreparedStatement provides mock statement execution.
type MockPreparedStatement struct {
	query      string
	parameters []driver.NamedValue
}

// BindParameters mock implementation.
func (m *MockPreparedStatement) BindParameters(ctx context.Context, args []driver.NamedValue) error {
	m.parameters = args
	return nil
}

// Execute mock implementation.
func (m *MockPreparedStatement) Execute(ctx context.Context) (int64, error) {
	// Mock: return 1 row affected
	return 1, nil
}

// ExecuteQuery mock implementation.
func (m *MockPreparedStatement) ExecuteQuery(ctx context.Context) (*ResultSet, error) {
	// Mock: return empty result set
	return &ResultSet{
		protocol: nil,
		columns:  []ColumnDescriptor{},
		rowData:  [][]interface{}{},
		position: 0,
		closed:   false,
	}, nil
}

// Close mock implementation.
func (m *MockPreparedStatement) Close() error {
	return nil
}

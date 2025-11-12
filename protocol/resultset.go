package protocol

import (
	"database/sql/driver"
	"reflect"
	"time"
)

// ResultSet represents a query result set.
type ResultSet struct {
	protocol *DRDAProtocol
	columns  []ColumnDescriptor
	rowData  [][]interface{}
	position int
	closed   bool
}

// ColumnDescriptor describes a column in a result set.
type ColumnDescriptor struct {
	Name      string
	Type      string
	Length    int64
	Precision int64
	Scale     int64
	Nullable  bool
}

// ColumnNames returns the names of all columns.
func (rs *ResultSet) ColumnNames() []string {
	names := make([]string, len(rs.columns))
	for i, col := range rs.columns {
		names[i] = col.Name
	}
	return names
}

// Next advances to the next row.
func (rs *ResultSet) Next() (bool, error) {
	if rs.closed {
		return false, nil
	}

	// Fetch next row from server
	if rs.position >= len(rs.rowData) {
		// Request more data from server
		if err := rs.fetchMoreRows(); err != nil {
			return false, err
		}
	}

	if rs.position >= len(rs.rowData) {
		return false, nil
	}

	rs.position++
	return true, nil
}

// Scan scans the current row into dest.
func (rs *ResultSet) Scan(dest []driver.Value) error {
	if rs.position <= 0 || rs.position > len(rs.rowData) {
		return driver.ErrSkip
	}

	row := rs.rowData[rs.position-1]
	for i := range dest {
		if i < len(row) {
			dest[i] = row[i]
		} else {
			dest[i] = nil
		}
	}
	return nil
}

// Close closes the result set.
func (rs *ResultSet) Close() error {
	if rs.closed {
		return nil
	}
	rs.closed = true

	// Send close cursor command if needed
	return nil
}

// fetchMoreRows fetches more rows from the server.
func (rs *ResultSet) fetchMoreRows() error {
	// Send CNTQRY (Continue Query) command to fetch more rows
	return nil
}

// ColumnTypeScanType returns the Go type that can be used to scan the column.
func (rs *ResultSet) ColumnTypeScanType(index int) reflect.Type {
	if index < 0 || index >= len(rs.columns) {
		return nil
	}

	col := rs.columns[index]
	switch col.Type {
	case "INTEGER", "INT", "SMALLINT", "BIGINT":
		return reflect.TypeOf(int64(0))
	case "REAL", "FLOAT", "DOUBLE", "DECFLOAT":
		return reflect.TypeOf(float64(0))
	case "DECIMAL", "NUMERIC":
		return reflect.TypeOf(float64(0))
	case "CHAR", "VARCHAR", "CLOB":
		return reflect.TypeOf("")
	case "DATE", "TIME", "TIMESTAMP":
		return reflect.TypeOf(time.Time{})
	case "BLOB", "BINARY", "VARBINARY":
		return reflect.TypeOf([]byte{})
	case "BOOLEAN":
		return reflect.TypeOf(false)
	default:
		return reflect.TypeOf("")
	}
}

// ColumnTypeDatabaseTypeName returns the database type name.
func (rs *ResultSet) ColumnTypeDatabaseTypeName(index int) string {
	if index < 0 || index >= len(rs.columns) {
		return ""
	}
	return rs.columns[index].Type
}

// ColumnTypeLength returns the column length.
func (rs *ResultSet) ColumnTypeLength(index int) (int64, bool) {
	if index < 0 || index >= len(rs.columns) {
		return 0, false
	}
	return rs.columns[index].Length, true
}

// ColumnTypeNullable returns whether the column can be null.
func (rs *ResultSet) ColumnTypeNullable(index int) (bool, bool) {
	if index < 0 || index >= len(rs.columns) {
		return false, false
	}
	return rs.columns[index].Nullable, true
}

// ColumnTypePrecisionScale returns the precision and scale.
func (rs *ResultSet) ColumnTypePrecisionScale(index int) (int64, int64, bool) {
	if index < 0 || index >= len(rs.columns) {
		return 0, 0, false
	}

	col := rs.columns[index]
	switch col.Type {
	case "DECIMAL", "NUMERIC":
		return col.Precision, col.Scale, true
	default:
		return 0, 0, false
	}
}

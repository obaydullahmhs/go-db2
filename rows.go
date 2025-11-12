package godb2

import (
	"database/sql/driver"
	"io"
	"reflect"

	"github.com/obaydullahmhs/go-db2/protocol"
)

// rows implements the database/sql/driver.Rows interface.
type rows struct {
	resultSet *protocol.ResultSet
	stmt      *protocol.PreparedStatement
	closed    bool
}

// Columns returns the names of the columns.
func (r *rows) Columns() []string {
	return r.resultSet.ColumnNames()
}

// Close closes the rows iterator.
func (r *rows) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	return r.resultSet.Close()
}

// Next is called to populate the next row of data into
// the provided slice.
func (r *rows) Next(dest []driver.Value) error {
	if r.closed {
		return io.EOF
	}

	hasNext, err := r.resultSet.Next()
	if err != nil {
		return err
	}
	if !hasNext {
		return io.EOF
	}

	return r.resultSet.Scan(dest)
}

// ColumnTypeScanType returns the value type that can be used to scan types into.
func (r *rows) ColumnTypeScanType(index int) reflect.Type {
	return r.resultSet.ColumnTypeScanType(index)
}

// ColumnTypeDatabaseTypeName returns the database system type name.
func (r *rows) ColumnTypeDatabaseTypeName(index int) string {
	return r.resultSet.ColumnTypeDatabaseTypeName(index)
}

// ColumnTypeLength returns the length of the column type.
func (r *rows) ColumnTypeLength(index int) (length int64, ok bool) {
	return r.resultSet.ColumnTypeLength(index)
}

// ColumnTypeNullable returns whether the column may be null.
func (r *rows) ColumnTypeNullable(index int) (nullable, ok bool) {
	return r.resultSet.ColumnTypeNullable(index)
}

// ColumnTypePrecisionScale returns the precision and scale for decimal types.
func (r *rows) ColumnTypePrecisionScale(index int) (precision, scale int64, ok bool) {
	return r.resultSet.ColumnTypePrecisionScale(index)
}

// Ensure rows implements all necessary interfaces
var _ driver.Rows = (*rows)(nil)
var _ driver.RowsColumnTypeScanType = (*rows)(nil)
var _ driver.RowsColumnTypeDatabaseTypeName = (*rows)(nil)
var _ driver.RowsColumnTypeLength = (*rows)(nil)
var _ driver.RowsColumnTypeNullable = (*rows)(nil)
var _ driver.RowsColumnTypePrecisionScale = (*rows)(nil)

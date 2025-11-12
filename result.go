package godb2

import "database/sql/driver"

// result implements the database/sql/driver.Result interface.
type result struct {
	lastInsertId int64
	rowsAffected int64
}

// LastInsertId returns the database's auto-generated ID
// after, for example, an INSERT into a table with primary key.
func (r *result) LastInsertId() (int64, error) {
	return r.lastInsertId, nil
}

// RowsAffected returns the number of rows affected by the query.
func (r *result) RowsAffected() (int64, error) {
	return r.rowsAffected, nil
}

// Ensure result implements the Result interface
var _ driver.Result = (*result)(nil)

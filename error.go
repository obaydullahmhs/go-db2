package godb2

import "fmt"

// Error represents a DB2 error.
type Error struct {
	SQLCode    int32
	SQLState   string
	Message    string
	ServerName string
}

// Error returns the error message.
func (e *Error) Error() string {
	return fmt.Sprintf("DB2 SQL Error: SQLCODE=%d, SQLSTATE=%s, MESSAGE=%s",
		e.SQLCode, e.SQLState, e.Message)
}

// NewError creates a new DB2 error.
func NewError(sqlCode int32, sqlState, message string) *Error {
	return &Error{
		SQLCode:  sqlCode,
		SQLState: sqlState,
		Message:  message,
	}
}

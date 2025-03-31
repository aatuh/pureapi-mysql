package errorchecker

import (
	"database/sql"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/pureapi/pureapi-framework/dbquery"
)

// MySQLErrorCode represents a MySQL error code.
type MySQLErrorCode uint16

// Constants for MySQL error codes.
const (
	ErrForeignConstraintCode MySQLErrorCode = 1452
	ErrDuplicateEntryCode    MySQLErrorCode = 1062
)

// ErrorChecker is a MySQL error checker.
type ErrorChecker struct{}

// NewErrorChecker returns a new ErrorChecker.
func NewErrorChecker() *ErrorChecker {
	return &ErrorChecker{}
}

// Check is a function used to check if an error is a MySQL error.
//
// Parameters:
//   - err: The error to check.
//
// Returns:
//   - error: The checked error.
func (c *ErrorChecker) Check(err error) error {
	if isMySQLErrorCode(err, ErrDuplicateEntryCode) {
		return dbquery.ErrDuplicateEntry.WithData(err)
	} else if isMySQLErrorCode(err, ErrForeignConstraintCode) {
		return dbquery.ErrForeignConstraint.WithData(err)
	} else if err == sql.ErrNoRows {
		return dbquery.ErrNoRows
	}
	return err
}

// isMySQLErrorCode checks whether 'err' is a mysql.MySQLError and if its Number
// matches the desired code.
func isMySQLErrorCode(err error, code MySQLErrorCode) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == uint16(code)
	}
	return false
}

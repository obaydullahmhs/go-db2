package types

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Null types for handling NULL values from database

// NullString represents a nullable string.
type NullString struct {
	String string
	Valid  bool
}

// NullInt64 represents a nullable int64.
type NullInt64 struct {
	Int64 int64
	Valid bool
}

// NullFloat64 represents a nullable float64.
type NullFloat64 struct {
	Float64 float64
	Valid   bool
}

// NullBool represents a nullable bool.
type NullBool struct {
	Bool  bool
	Valid bool
}

// NullTime represents a nullable time.Time.
type NullTime struct {
	Time  time.Time
	Valid bool
}

// FormatValue formats a Go value for display.
func FormatValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}

	switch val := v.(type) {
	case string:
		return fmt.Sprintf("'%s'", val)
	case int, int8, int16, int32, int64:
		return fmt.Sprintf("%d", val)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", val)
	case float32, float64:
		return fmt.Sprintf("%f", val)
	case bool:
		if val {
			return "TRUE"
		}
		return "FALSE"
	case time.Time:
		return fmt.Sprintf("'%s'", val.Format("2006-01-02 15:04:05"))
	case []byte:
		return fmt.Sprintf("X'%X'", val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// ParseValue parses a string value into the appropriate Go type.
func ParseValue(s string, targetType DB2Type) (interface{}, error) {
	s = strings.TrimSpace(s)

	if strings.ToUpper(s) == "NULL" {
		return nil, nil
	}

	switch targetType {
	case TypeSmallInt, TypeInteger, TypeBigInt:
		return strconv.ParseInt(s, 10, 64)

	case TypeDecimal, TypeNumeric, TypeReal, TypeDouble, TypeDecFloat:
		return strconv.ParseFloat(s, 64)

	case TypeChar, TypeVarchar, TypeLongVarchar, TypeClob:
		// Remove quotes if present
		if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
			return s[1 : len(s)-1], nil
		}
		return s, nil

	case TypeBoolean:
		s = strings.ToUpper(s)
		if s == "TRUE" || s == "1" {
			return true, nil
		} else if s == "FALSE" || s == "0" {
			return false, nil
		}
		return false, fmt.Errorf("invalid boolean value: %s", s)

	case TypeDate:
		return time.Parse("2006-01-02", s)

	case TypeTime:
		return time.Parse("15:04:05", s)

	case TypeTimestamp:
		formats := []string{
			"2006-01-02 15:04:05.000000",
			"2006-01-02 15:04:05",
			time.RFC3339,
		}
		for _, format := range formats {
			if t, err := time.Parse(format, s); err == nil {
				return t, nil
			}
		}
		return nil, fmt.Errorf("unable to parse timestamp: %s", s)

	default:
		return s, nil
	}
}

// IsNumericType returns true if the DB2 type is numeric.
func IsNumericType(t DB2Type) bool {
	switch t {
	case TypeSmallInt, TypeInteger, TypeBigInt,
		TypeDecimal, TypeNumeric, TypeReal, TypeDouble, TypeDecFloat:
		return true
	default:
		return false
	}
}

// IsStringType returns true if the DB2 type is a string type.
func IsStringType(t DB2Type) bool {
	switch t {
	case TypeChar, TypeVarchar, TypeLongVarchar, TypeClob,
		TypeGraphic, TypeVarGraphic, TypeLongVarGraphic, TypeDbClob:
		return true
	default:
		return false
	}
}

// IsDateTimeType returns true if the DB2 type is a date/time type.
func IsDateTimeType(t DB2Type) bool {
	switch t {
	case TypeDate, TypeTime, TypeTimestamp:
		return true
	default:
		return false
	}
}

// IsBinaryType returns true if the DB2 type is a binary type.
func IsBinaryType(t DB2Type) bool {
	switch t {
	case TypeBinary, TypeVarBinary, TypeBlob:
		return true
	default:
		return false
	}
}

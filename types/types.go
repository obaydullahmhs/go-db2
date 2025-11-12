// Package types provides DB2 data type conversions between Go and DB2 types.
package types

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// DB2Type represents a DB2 data type.
type DB2Type int

const (
	// Numeric types
	TypeSmallInt DB2Type = iota
	TypeInteger
	TypeBigInt
	TypeDecimal
	TypeNumeric
	TypeReal
	TypeDouble
	TypeDecFloat

	// String types
	TypeChar
	TypeVarchar
	TypeLongVarchar
	TypeClob
	TypeGraphic
	TypeVarGraphic
	TypeLongVarGraphic
	TypeDbClob

	// Binary types
	TypeBinary
	TypeVarBinary
	TypeBlob

	// Date/Time types
	TypeDate
	TypeTime
	TypeTimestamp

	// Other types
	TypeBoolean
	TypeXML
	TypeRowID
)

// ConvertToDriver converts a Go value to a driver.Value for DB2.
func ConvertToDriver(v interface{}) (driver.Value, error) {
	if v == nil {
		return nil, nil
	}

	switch val := v.(type) {
	case int, int8, int16, int32, int64:
		return val, nil
	case uint, uint8, uint16, uint32, uint64:
		return int64(val.(uint64)), nil
	case float32, float64:
		return val, nil
	case bool:
		return val, nil
	case string:
		return val, nil
	case []byte:
		return val, nil
	case time.Time:
		return val, nil
	default:
		return nil, fmt.Errorf("unsupported type: %T", v)
	}
}

// ConvertFromDB2 converts a DB2 value to the appropriate Go type.
func ConvertFromDB2(data []byte, dbType DB2Type) (interface{}, error) {
	if data == nil {
		return nil, nil
	}

	switch dbType {
	case TypeSmallInt, TypeInteger, TypeBigInt:
		return convertToInt(data)
	case TypeDecimal, TypeNumeric, TypeReal, TypeDouble, TypeDecFloat:
		return convertToFloat(data)
	case TypeChar, TypeVarchar, TypeLongVarchar, TypeClob:
		return string(data), nil
	case TypeBinary, TypeVarBinary, TypeBlob:
		return data, nil
	case TypeDate:
		return convertToDate(data)
	case TypeTime:
		return convertToTime(data)
	case TypeTimestamp:
		return convertToTimestamp(data)
	case TypeBoolean:
		return convertToBool(data)
	default:
		return string(data), nil
	}
}

func convertToInt(data []byte) (int64, error) {
	// Implement conversion from bytes to int64
	if len(data) == 0 {
		return 0, nil
	}

	// Handle different integer sizes
	switch len(data) {
	case 1:
		return int64(int8(data[0])), nil
	case 2:
		return int64(int16(data[0])<<8 | int16(data[1])), nil
	case 4:
		return int64(int32(data[0])<<24 | int32(data[1])<<16 | int32(data[2])<<8 | int32(data[3])), nil
	case 8:
		return int64(data[0])<<56 | int64(data[1])<<48 | int64(data[2])<<40 | int64(data[3])<<32 |
			int64(data[4])<<24 | int64(data[5])<<16 | int64(data[6])<<8 | int64(data[7]), nil
	default:
		return 0, fmt.Errorf("invalid integer size: %d bytes", len(data))
	}
}

func convertToFloat(data []byte) (float64, error) {
	// Implement conversion from bytes to float64
	if len(data) == 0 {
		return 0.0, nil
	}

	// For now, parse as string representation
	// TODO: Implement proper binary float conversion
	return 0.0, fmt.Errorf("float conversion not yet implemented")
}

func convertToDate(data []byte) (time.Time, error) {
	// Implement conversion from bytes to time.Time (date only)
	// DB2 DATE format: YYYY-MM-DD
	if len(data) == 0 {
		return time.Time{}, nil
	}

	// Parse string representation
	dateStr := string(data)
	return time.Parse("2006-01-02", dateStr)
}

func convertToTime(data []byte) (time.Time, error) {
	// Implement conversion from bytes to time.Time (time only)
	// DB2 TIME format: HH:MM:SS
	if len(data) == 0 {
		return time.Time{}, nil
	}

	// Parse string representation
	timeStr := string(data)
	return time.Parse("15:04:05", timeStr)
}

func convertToTimestamp(data []byte) (time.Time, error) {
	// Implement conversion from bytes to time.Time (full timestamp)
	// DB2 TIMESTAMP format: YYYY-MM-DD-HH.MM.SS.nnnnnn
	if len(data) == 0 {
		return time.Time{}, nil
	}

	// Parse string representation
	tsStr := string(data)
	// Try multiple formats
	formats := []string{
		"2006-01-02-15.04.05.000000",
		"2006-01-02 15:04:05.000000",
		"2006-01-02 15:04:05",
		time.RFC3339,
	}

	for _, format := range formats {
		if t, err := time.Parse(format, tsStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse timestamp: %s", tsStr)
}

func convertToBool(data []byte) (bool, error) {
	if len(data) == 0 {
		return false, nil
	}
	return data[0] != 0, nil
}

// GetDB2TypeName returns the DB2 type name as a string.
func GetDB2TypeName(t DB2Type) string {
	names := map[DB2Type]string{
		TypeSmallInt:       "SMALLINT",
		TypeInteger:        "INTEGER",
		TypeBigInt:         "BIGINT",
		TypeDecimal:        "DECIMAL",
		TypeNumeric:        "NUMERIC",
		TypeReal:           "REAL",
		TypeDouble:         "DOUBLE",
		TypeDecFloat:       "DECFLOAT",
		TypeChar:           "CHAR",
		TypeVarchar:        "VARCHAR",
		TypeLongVarchar:    "LONG VARCHAR",
		TypeClob:           "CLOB",
		TypeGraphic:        "GRAPHIC",
		TypeVarGraphic:     "VARGRAPHIC",
		TypeLongVarGraphic: "LONG VARGRAPHIC",
		TypeDbClob:         "DBCLOB",
		TypeBinary:         "BINARY",
		TypeVarBinary:      "VARBINARY",
		TypeBlob:           "BLOB",
		TypeDate:           "DATE",
		TypeTime:           "TIME",
		TypeTimestamp:      "TIMESTAMP",
		TypeBoolean:        "BOOLEAN",
		TypeXML:            "XML",
		TypeRowID:          "ROWID",
	}

	if name, ok := names[t]; ok {
		return name
	}
	return "UNKNOWN"
}

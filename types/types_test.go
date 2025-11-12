package types

import (
	"testing"
	"time"
)

func TestGetDB2TypeName(t *testing.T) {
	tests := []struct {
		dbType   DB2Type
		expected string
	}{
		{TypeInteger, "INTEGER"},
		{TypeVarchar, "VARCHAR"},
		{TypeTimestamp, "TIMESTAMP"},
		{TypeDecimal, "DECIMAL"},
		{TypeBlob, "BLOB"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := GetDB2TypeName(tt.dbType)
			if result != tt.expected {
				t.Errorf("GetDB2TypeName(%v) = %v, want %v", tt.dbType, result, tt.expected)
			}
		})
	}
}

func TestIsNumericType(t *testing.T) {
	if !IsNumericType(TypeInteger) {
		t.Error("INTEGER should be numeric")
	}
	if !IsNumericType(TypeDecimal) {
		t.Error("DECIMAL should be numeric")
	}
	if IsNumericType(TypeVarchar) {
		t.Error("VARCHAR should not be numeric")
	}
}

func TestIsStringType(t *testing.T) {
	if !IsStringType(TypeVarchar) {
		t.Error("VARCHAR should be string type")
	}
	if !IsStringType(TypeChar) {
		t.Error("CHAR should be string type")
	}
	if IsStringType(TypeInteger) {
		t.Error("INTEGER should not be string type")
	}
}

func TestIsDateTimeType(t *testing.T) {
	if !IsDateTimeType(TypeDate) {
		t.Error("DATE should be datetime type")
	}
	if !IsDateTimeType(TypeTimestamp) {
		t.Error("TIMESTAMP should be datetime type")
	}
	if IsDateTimeType(TypeInteger) {
		t.Error("INTEGER should not be datetime type")
	}
}

func TestParseValue(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		targetType DB2Type
		wantErr    bool
	}{
		{"Integer", "123", TypeInteger, false},
		{"Float", "123.45", TypeDouble, false},
		{"String", "'hello'", TypeVarchar, false},
		{"Date", "2024-01-15", TypeDate, false},
		{"Boolean True", "TRUE", TypeBoolean, false},
		{"Boolean False", "FALSE", TypeBoolean, false},
		{"NULL", "NULL", TypeInteger, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseValue(tt.input, tt.targetType)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{"Nil", nil, "NULL"},
		{"String", "hello", "'hello'"},
		{"Int", 42, "42"},
		{"Bool True", true, "TRUE"},
		{"Bool False", false, "FALSE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatValue(tt.input)
			if result != tt.expected {
				t.Errorf("FormatValue(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestConvertToTimestamp(t *testing.T) {
	// Test timestamp conversion
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"Standard format", "2024-01-15 10:30:45", false},
		{"With microseconds", "2024-01-15 10:30:45.123456", false},
		{"Invalid format", "not-a-timestamp", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseValue(tt.input, TypeTimestamp)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseValue() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNullTypes(t *testing.T) {
	// Test NullString
	ns := NullString{String: "test", Valid: true}
	if !ns.Valid {
		t.Error("NullString should be valid")
	}

	// Test NullInt64
	ni := NullInt64{Int64: 42, Valid: true}
	if ni.Int64 != 42 {
		t.Errorf("NullInt64 value = %d, want 42", ni.Int64)
	}

	// Test NullTime
	now := time.Now()
	nt := NullTime{Time: now, Valid: true}
	if !nt.Valid {
		t.Error("NullTime should be valid")
	}
}

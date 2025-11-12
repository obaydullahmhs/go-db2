package protocol

import (
	"context"
	"testing"
)

func TestMockProtocol(t *testing.T) {
	mock := NewMockProtocol()

	// Test initial state
	if mock.connected {
		t.Error("Mock should not be connected initially")
	}

	// Test connection sequence
	if err := mock.ExchangeServerAttributes(); err != nil {
		t.Fatalf("ExchangeServerAttributes() error = %v", err)
	}

	if !mock.connected {
		t.Error("Mock should be connected after ExchangeServerAttributes")
	}

	// Test authentication
	if err := mock.Authenticate("testuser", "testpass"); err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}

	// Test database access
	if err := mock.AccessDatabase("TESTDB"); err != nil {
		t.Fatalf("AccessDatabase() error = %v", err)
	}

	// Test ping
	ctx := context.Background()
	if err := mock.Ping(ctx); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	// Test transaction
	if err := mock.BeginTransaction(ctx, IsolationLevelReadCommitted, false); err != nil {
		t.Fatalf("BeginTransaction() error = %v", err)
	}

	if !mock.inTx {
		t.Error("Mock should be in transaction")
	}

	if err := mock.CommitTransaction(ctx); err != nil {
		t.Fatalf("CommitTransaction() error = %v", err)
	}

	if mock.inTx {
		t.Error("Mock should not be in transaction after commit")
	}

	// Test statement preparation
	stmt, err := mock.Prepare(ctx, "SELECT * FROM test")
	if err != nil {
		t.Fatalf("Prepare() error = %v", err)
	}

	if stmt == nil {
		t.Error("Prepare() returned nil statement")
	}

	// Test disconnect
	if err := mock.Disconnect(); err != nil {
		t.Fatalf("Disconnect() error = %v", err)
	}

	if mock.connected {
		t.Error("Mock should not be connected after disconnect")
	}
}

func TestGetCodePointName(t *testing.T) {
	tests := []struct {
		codePoint uint16
		expected  string
	}{
		{EXCSAT, "EXCSAT"},
		{SECCHK, "SECCHK"},
		{ACCRDB, "ACCRDB"},
		{RDBCMM, "RDBCMM"},
		{0xFFFF, "0xFFFF"}, // Unknown code point
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			result := GetCodePointName(tt.codePoint)
			if result != tt.expected {
				t.Errorf("GetCodePointName(0x%04X) = %v, want %v", tt.codePoint, result, tt.expected)
			}
		})
	}
}

func TestDDMCommand(t *testing.T) {
	cmd := &DDMCommand{
		CodePoint: EXCSAT,
		Data: []DDMParameter{
			{CodePoint: 0x1144, Data: []byte("Test")},
		},
	}

	if err := ValidateCommand(cmd); err != nil {
		t.Errorf("ValidateCommand() error = %v", err)
	}

	// Test nil command
	if err := ValidateCommand(nil); err == nil {
		t.Error("ValidateCommand() should error on nil command")
	}

	// Test command with zero code point
	invalidCmd := &DDMCommand{CodePoint: 0}
	if err := ValidateCommand(invalidCmd); err == nil {
		t.Error("ValidateCommand() should error on zero code point")
	}
}

func TestEncodeDecodeEBCDIC(t *testing.T) {
	testStr := "Hello, DB2!"

	encoded := EncodeEBCDIC(testStr)
	if len(encoded) == 0 {
		t.Error("EncodeEBCDIC() returned empty result")
	}

	decoded := DecodeEBCDIC(encoded)
	if decoded != testStr {
		t.Errorf("DecodeEBCDIC(EncodeEBCDIC(%s)) = %s, want %s", testStr, decoded, testStr)
	}
}

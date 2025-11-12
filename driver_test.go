package godb2_test

import (
	"database/sql"
	"testing"

	_ "github.com/obaydullahmhs/go-db2"
	godb2 "github.com/obaydullahmhs/go-db2"
)

func TestDriverRegistration(t *testing.T) {
	// Test that the driver is registered
	drivers := sql.Drivers()
	found := false
	for _, d := range drivers {
		if d == "db2" {
			found = true
			break
		}
	}
	if !found {
		t.Error("DB2 driver not registered")
	}
}

func TestDSNParsing(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		wantErr bool
	}{
		{
			name:    "Valid DSN",
			dsn:     "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password",
			wantErr: false,
		},
		{
			name:    "Missing hostname",
			dsn:     "port=50000;database=SAMPLE;uid=db2inst1;pwd=password",
			wantErr: true,
		},
		{
			name:    "Missing database",
			dsn:     "hostname=localhost;port=50000;uid=db2inst1;pwd=password",
			wantErr: true,
		},
		{
			name:    "Missing username",
			dsn:     "hostname=localhost;port=50000;database=SAMPLE;pwd=password",
			wantErr: true,
		},
		{
			name:    "Empty DSN",
			dsn:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := godb2.ValidateDSN(tt.dsn)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDSN() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFormatDSN(t *testing.T) {
	dsn := godb2.FormatDSN("localhost", "SAMPLE", "db2inst1", "password", 50000)
	expected := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"
	if dsn != expected {
		t.Errorf("FormatDSN() = %v, want %v", dsn, expected)
	}
}

func TestParseDSN(t *testing.T) {
	dsn := "hostname=myhost;port=50001;database=MYDB;uid=user;pwd=pass"
	hostname, database, username, password, port, err := godb2.ParseDSN(dsn)

	if err != nil {
		t.Fatalf("ParseDSN() error = %v", err)
	}

	if hostname != "myhost" {
		t.Errorf("hostname = %v, want myhost", hostname)
	}
	if database != "MYDB" {
		t.Errorf("database = %v, want MYDB", database)
	}
	if username != "user" {
		t.Errorf("username = %v, want user", username)
	}
	if password != "pass" {
		t.Errorf("password = %v, want pass", password)
	}
	if port != 50001 {
		t.Errorf("port = %v, want 50001", port)
	}
}

func TestVersion(t *testing.T) {
	ver := godb2.GetVersion()

	if ver["driver"] != "db2" {
		t.Errorf("driver name = %v, want db2", ver["driver"])
	}
	if ver["version"] == "" {
		t.Error("version is empty")
	}
	if ver["protocol"] == "" {
		t.Error("protocol is empty")
	}
}

// Note: Connection tests require a real DB2 server
// Uncomment and configure when testing against real server

/*
func TestConnection(t *testing.T) {
	// Configure with your actual DB2 server
	dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"

	db, err := sql.Open("db2", dsn)
	if err != nil {
		t.Fatalf("Failed to open connection: %v", err)
	}
	defer db.Close()

	// Test ping
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}
}

func TestQuery(t *testing.T) {
	dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"

	db, err := sql.Open("db2", dsn)
	if err != nil {
		t.Fatalf("Failed to open connection: %v", err)
	}
	defer db.Close()

	// Simple query
	var result int
	err = db.QueryRow("SELECT 1 FROM SYSIBM.SYSDUMMY1").Scan(&result)
	if err != nil {
		t.Fatalf("Failed to query: %v", err)
	}

	if result != 1 {
		t.Errorf("Expected 1, got %d", result)
	}
}
*/

package main

import (
	"fmt"

	godb2 "github.com/obaydullahmhs/go-db2"
)

func main() {
	fmt.Println("=== go-db2 Driver Information ===")
	fmt.Println()

	// Get version info
	version := godb2.GetVersion()
	for k, v := range version {
		fmt.Printf("%-10s: %s\n", k, v)
	}
	fmt.Println()

	// Demonstrate DSN parsing and validation
	fmt.Println("=== DSN Examples ===")
	fmt.Println()

	// Example 1: Valid DSN
	dsn1 := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"
	fmt.Printf("DSN: %s\n", dsn1)
	if err := godb2.ValidateDSN(dsn1); err != nil {
		fmt.Printf("❌ Invalid: %v\n", err)
	} else {
		fmt.Println("✅ Valid DSN")
		hostname, database, username, _, port, _ := godb2.ParseDSN(dsn1)
		fmt.Printf("   Hostname: %s\n", hostname)
		fmt.Printf("   Port: %d\n", port)
		fmt.Printf("   Database: %s\n", database)
		fmt.Printf("   Username: %s\n", username)
	}
	fmt.Println()

	// Example 2: Invalid DSN (missing database)
	dsn2 := "hostname=localhost;port=50000;uid=db2inst1;pwd=password"
	fmt.Printf("DSN: %s\n", dsn2)
	if err := godb2.ValidateDSN(dsn2); err != nil {
		fmt.Printf("❌ Invalid: %v\n", err)
	} else {
		fmt.Println("✅ Valid DSN")
	}
	fmt.Println()

	// Example 3: Format DSN from components
	fmt.Println("=== Building DSN from components ===")
	hostname := "myserver.example.com"
	database := "PRODDB"
	username := "dbuser"
	password := "secret"
	port := 50001

	dsn3 := godb2.FormatDSN(hostname, database, username, password, port)
	fmt.Printf("Generated DSN: %s\n", dsn3)
	fmt.Println()

	// Usage example
	fmt.Println("=== Usage Example ===")
	fmt.Print(`
package main

import (
	"database/sql"
	_ "github.com/obaydullahmhs/go-db2"
)

func main() {
	// Connect to DB2
	dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"
	db, err := sql.Open("db2", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		panic(err)
	}

	// Query data
	rows, err := db.Query("SELECT * FROM employees")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	// Process results...
}
`)

	fmt.Println()
	fmt.Println("=== Getting Started ===")
	fmt.Println()
	fmt.Println("1. Install the driver:")
	fmt.Println("   go get github.com/obaydullahmhs/go-db2")
	fmt.Println()
	fmt.Println("2. Import in your code:")
	fmt.Println(`   import _ "github.com/obaydullahmhs/go-db2"`)
	fmt.Println()
	fmt.Println("3. Use with database/sql:")
	fmt.Println(`   db, _ := sql.Open("db2", "hostname=...;database=...;uid=...;pwd=...")`)
	fmt.Println()
	fmt.Println("For more examples, see the examples/ directory")
	fmt.Println()
	fmt.Println("📚 Documentation:")
	fmt.Println("   - README.md - User guide")
	fmt.Println("   - ARCHITECTURE.md - Technical details")
	fmt.Println("   - MIGRATION.md - Migration from go_ibm_db")
	fmt.Println()
	fmt.Println("⚠️  Note: This driver is in active development.")
	fmt.Println("   The DRDA protocol implementation is ongoing.")
	fmt.Println("   For production use, consider go_ibm_db (CGO-based).")
}

package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/obaydullahmhs/go-db2"
)

func main() {
	dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password;timeout=10"

	db, err := sql.Open("db2", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Ping with context
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Failed to ping: %v", err)
	}
	fmt.Println("Connected to DB2!")

	// Prepared statement with context
	stmt, err := db.PrepareContext(ctx, "SELECT CURRENT TIMESTAMP FROM SYSIBM.SYSDUMMY1")
	if err != nil {
		log.Fatalf("Failed to prepare: %v", err)
	}
	defer stmt.Close()

	var timestamp string
	err = stmt.QueryRowContext(ctx).Scan(&timestamp)
	if err != nil {
		log.Fatalf("Failed to query: %v", err)
	}
	fmt.Printf("Current timestamp: %s\n", timestamp)

	// Query with context
	rows, err := db.QueryContext(ctx, "SELECT * FROM SYSIBM.SYSTABLES FETCH FIRST 5 ROWS ONLY")
	if err != nil {
		log.Fatalf("Failed to query: %v", err)
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		log.Fatalf("Failed to get columns: %v", err)
	}
	fmt.Printf("\nColumns: %v\n", columns)

	// Transaction with isolation level
	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
		ReadOnly:  false,
	})
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	// Execute in transaction
	_, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS test_ctx (id INT)")
	if err != nil {
		tx.Rollback()
		log.Fatalf("Failed to execute: %v", err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("Failed to commit: %v", err)
	}

	fmt.Println("Advanced features demonstrated successfully!")

	// Cleanup
	db.ExecContext(ctx, "DROP TABLE test_ctx")
}

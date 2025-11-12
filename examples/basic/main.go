package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/obaydullahmhs/go-db2"
)

func main() {
	// Connection string format:
	// hostname=<host>;port=<port>;database=<dbname>;uid=<username>;pwd=<password>
	dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"

	// Open connection
	db, err := sql.Open("db2", dsn)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	fmt.Println("Successfully connected to DB2!")

	// Create a table
	createTable := `
		CREATE TABLE IF NOT EXISTS employees (
			id INTEGER NOT NULL,
			name VARCHAR(100),
			salary DECIMAL(10,2),
			hire_date DATE,
			PRIMARY KEY (id)
		)
	`
	_, err = db.Exec(createTable)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	fmt.Println("Table created successfully!")

	// Insert data
	insertSQL := "INSERT INTO employees (id, name, salary, hire_date) VALUES (?, ?, ?, ?)"
	result, err := db.Exec(insertSQL, 1, "John Doe", 50000.00, "2024-01-15")
	if err != nil {
		log.Fatalf("Failed to insert data: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	fmt.Printf("Inserted %d row(s)\n", rowsAffected)

	// Query data
	querySQL := "SELECT id, name, salary, hire_date FROM employees WHERE id = ?"
	row := db.QueryRow(querySQL, 1)

	var id int
	var name string
	var salary float64
	var hireDate string

	err = row.Scan(&id, &name, &salary, &hireDate)
	if err != nil {
		log.Fatalf("Failed to scan row: %v", err)
	}

	fmt.Printf("Employee: ID=%d, Name=%s, Salary=%.2f, Hire Date=%s\n",
		id, name, salary, hireDate)

	// Query multiple rows
	rows, err := db.Query("SELECT id, name FROM employees")
	if err != nil {
		log.Fatalf("Failed to query: %v", err)
	}
	defer rows.Close()

	fmt.Println("\nAll employees:")
	for rows.Next() {
		err := rows.Scan(&id, &name)
		if err != nil {
			log.Fatalf("Failed to scan: %v", err)
		}
		fmt.Printf("  ID=%d, Name=%s\n", id, name)
	}

	// Transaction example
	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}

	_, err = tx.Exec("UPDATE employees SET salary = salary * 1.1 WHERE id = ?", 1)
	if err != nil {
		tx.Rollback()
		log.Fatalf("Failed to update: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		log.Fatalf("Failed to commit: %v", err)
	}
	fmt.Println("\nTransaction committed successfully!")

	// Cleanup
	_, err = db.Exec("DROP TABLE employees")
	if err != nil {
		log.Printf("Warning: Failed to drop table: %v", err)
	}

	fmt.Println("Example completed successfully!")
}

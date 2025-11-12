# go-db2 Examples

This directory contains example programs demonstrating how to use the go-db2 pure Go driver for IBM DB2.

## Examples

### Basic Example (`basic/`)
Demonstrates basic database operations:
- Connecting to DB2
- Creating tables
- Inserting data
- Querying data
- Using prepared statements
- Transactions

To run:
```bash
cd basic
go run main.go
```

### Advanced Example (`advanced/`)
Demonstrates advanced features:
- Context support with timeouts
- Connection pooling
- Prepared statements with context
- Transaction isolation levels
- Query cancellation

To run:
```bash
cd advanced
go run main.go
```

## Configuration

Before running the examples, update the DSN (Data Source Name) in each example with your actual DB2 server details:

```go
dsn := "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password"
```

### DSN Parameters

- `hostname` - DB2 server hostname
- `port` - DB2 server port (default: 50000)
- `database` - Database name
- `uid` - Username
- `pwd` - Password
- `timeout` - Connection timeout in seconds (optional)
- `ssl` - Enable SSL connection (optional, true/false)

## Requirements

- Go 1.22 or later
- Access to a DB2 server (local or remote)
- Appropriate credentials with necessary permissions

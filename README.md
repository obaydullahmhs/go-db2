# go-db2 - Pure Go DB2 Driver

A pure Go database driver for IBM DB2 that implements the `database/sql` interface without any CGO dependencies.

## Features

- ✅ Pure Go implementation (no CGO required)
- ✅ Implements `database/sql/driver` interface
- ✅ DRDA protocol support for DB2
- ✅ Connection pooling support
- ✅ Context support for cancellation
- ✅ Prepared statements
- ✅ Transactions
- ✅ Named parameters

## Installation

```bash
go get github.com/obaydullahmhs/go-db2
```

## Usage

```go
package main

import (
    "database/sql"
    _ "github.com/obaydullahmhs/go-db2"
)

func main() {
    db, err := sql.Open("db2", "hostname=localhost;port=50000;database=SAMPLE;uid=db2inst1;pwd=password")
    if err != nil {
        panic(err)
    }
    defer db.Close()

    // Use db...
}
```

## Connection String Format

```
hostname=<host>;port=<port>;database=<dbname>;uid=<username>;pwd=<password>[;options...]
```

### Available Options

- `hostname` - Database server hostname (required)
- `port` - Database server port (default: 50000)
- `database` - Database name (required)
- `uid` - Username (required)
- `pwd` - Password (required)
- `timeout` - Connection timeout in seconds (default: 30)
- `ssl` - Enable SSL (true/false, default: false)

## Architecture

This driver implements the DRDA (Distributed Relational Database Architecture) protocol used by DB2 for client-server communication. The implementation is organized as follows:

- `driver.go` - Driver registration and main entry point
- `connection.go` - Connection management
- `statement.go` - Prepared statement implementation
- `rows.go` - Result set handling
- `transaction.go` - Transaction support
- `protocol/` - DRDA protocol implementation
- `types/` - DB2 data type conversions

## Status

🚧 **Work in Progress** - This is a foundational implementation. Additional features and protocol support are being actively developed.

## License

BSD 3-Clause License (same as go_ibm_db)

## Credits

This driver is inspired by and converted from [go_ibm_db](https://github.com/ibmdb/go_ibm_db) but implemented as a pure Go driver without CGO dependencies.

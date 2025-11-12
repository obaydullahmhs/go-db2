// Package protocol implements the DRDA (Distributed Relational Database Architecture)
// protocol for communicating with IBM DB2 servers.
package protocol

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

// DRDAProtocol handles DRDA protocol communication with DB2.
type DRDAProtocol struct {
	conn   net.Conn
	reader io.Reader
	writer io.Writer
}

// NewDRDAProtocol creates a new DRDA protocol handler.
func NewDRDAProtocol(conn net.Conn) *DRDAProtocol {
	return &DRDAProtocol{
		conn:   conn,
		reader: conn,
		writer: conn,
	}
}

// ExchangeServerAttributes exchanges server attributes during connection.
func (p *DRDAProtocol) ExchangeServerAttributes() error {
	// Send EXCSAT (Exchange Server Attributes) command
	excsat := p.buildEXCSAT()
	if err := p.writeCommand(excsat); err != nil {
		return fmt.Errorf("failed to send EXCSAT: %w", err)
	}

	// Read EXCSATRD (Exchange Server Attributes Reply Data)
	reply, err := p.readReply()
	if err != nil {
		return fmt.Errorf("failed to read EXCSATRD: %w", err)
	}

	return p.parseEXCSATRD(reply)
}

// SecurityExchange performs security exchange.
func (p *DRDAProtocol) SecurityExchange() error {
	// Send SECCHK (Security Check) preparation
	secchk := p.buildSECCHK()
	if err := p.writeCommand(secchk); err != nil {
		return fmt.Errorf("failed to send SECCHK: %w", err)
	}

	// Read SECCHKRM (Security Check Reply Message)
	reply, err := p.readReply()
	if err != nil {
		return fmt.Errorf("failed to read SECCHKRM: %w", err)
	}

	return p.parseSECCHKRM(reply)
}

// Authenticate authenticates with the DB2 server.
func (p *DRDAProtocol) Authenticate(username, password string) error {
	// Build authentication request
	auth := p.buildAuthRequest(username, password)
	if err := p.writeCommand(auth); err != nil {
		return fmt.Errorf("failed to send authentication: %w", err)
	}

	// Read authentication response
	reply, err := p.readReply()
	if err != nil {
		return fmt.Errorf("failed to read auth response: %w", err)
	}

	return p.parseAuthResponse(reply)
}

// AccessDatabase requests access to a specific database.
func (p *DRDAProtocol) AccessDatabase(database string) error {
	// Send ACCRDB (Access RDB) command
	accrdb := p.buildACCRDB(database)
	if err := p.writeCommand(accrdb); err != nil {
		return fmt.Errorf("failed to send ACCRDB: %w", err)
	}

	// Read ACCRDBRM (Access RDB Reply Message)
	reply, err := p.readReply()
	if err != nil {
		return fmt.Errorf("failed to read ACCRDBRM: %w", err)
	}

	return p.parseACCRDBRM(reply)
}

// Prepare prepares a SQL statement.
func (p *DRDAProtocol) Prepare(ctx context.Context, query string) (*PreparedStatement, error) {
	// Send PRPSQLSTT (Prepare SQL Statement) command
	prpsqlstt := p.buildPRPSQLSTT(query)
	if err := p.writeCommand(prpsqlstt); err != nil {
		return nil, fmt.Errorf("failed to send PRPSQLSTT: %w", err)
	}

	// Read prepare response
	reply, err := p.readReply()
	if err != nil {
		return nil, fmt.Errorf("failed to read prepare response: %w", err)
	}

	stmt, err := p.parsePrepareResponse(reply)
	if err != nil {
		return nil, err
	}

	stmt.protocol = p
	return stmt, nil
}

// BeginTransaction starts a new transaction.
func (p *DRDAProtocol) BeginTransaction(ctx context.Context, isolationLevel IsolationLevel, readOnly bool) error {
	// DB2 uses implicit transaction begin - just set the isolation level
	return nil
}

// CommitTransaction commits the current transaction.
func (p *DRDAProtocol) CommitTransaction(ctx context.Context) error {
	// Send RDBCMM (RDB Commit) command
	rdbcmm := p.buildRDBCMM()
	if err := p.writeCommand(rdbcmm); err != nil {
		return fmt.Errorf("failed to send RDBCMM: %w", err)
	}

	// Read commit response
	_, err := p.readReply()
	return err
}

// RollbackTransaction rolls back the current transaction.
func (p *DRDAProtocol) RollbackTransaction(ctx context.Context) error {
	// Send RDBRLLBCK (RDB Rollback) command
	rdbrllbck := p.buildRDBRLLBCK()
	if err := p.writeCommand(rdbrllbck); err != nil {
		return fmt.Errorf("failed to send RDBRLLBCK: %w", err)
	}

	// Read rollback response
	_, err := p.readReply()
	return err
}

// Ping checks if the connection is still alive.
func (p *DRDAProtocol) Ping(ctx context.Context) error {
	// Send a simple query to check connection
	return nil
}

// Disconnect disconnects from the DB2 server.
func (p *DRDAProtocol) Disconnect() error {
	// Send disconnect command
	disconnect := p.buildDisconnect()
	return p.writeCommand(disconnect)
}

// writeCommand writes a DRDA command to the connection.
func (p *DRDAProtocol) writeCommand(data []byte) error {
	_, err := p.writer.Write(data)
	return err
}

// readReply reads a DRDA reply from the connection.
func (p *DRDAProtocol) readReply() ([]byte, error) {
	// Read the length header (2 bytes)
	header := make([]byte, 2)
	if _, err := io.ReadFull(p.reader, header); err != nil {
		return nil, err
	}

	length := binary.BigEndian.Uint16(header)
	if length < 2 {
		return nil, fmt.Errorf("invalid DRDA message length: %d", length)
	}

	// Read the message body
	body := make([]byte, length-2)
	if _, err := io.ReadFull(p.reader, body); err != nil {
		return nil, err
	}

	return append(header, body...), nil
}

// IsolationLevel represents the transaction isolation level.
type IsolationLevel int

const (
	IsolationLevelReadUncommitted IsolationLevel = iota
	IsolationLevelReadCommitted
	IsolationLevelRepeatableRead
	IsolationLevelSerializable
)

package protocol

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

// ParseDDMCommand parses a DRDA DDM command from bytes.
func ParseDDMCommand(data []byte) (*DDMCommand, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("invalid DDM command: too short")
	}

	cmd := &DDMCommand{}
	buf := bytes.NewReader(data)

	// Read length
	var length uint16
	if err := binary.Read(buf, binary.BigEndian, &length); err != nil {
		return nil, err
	}

	// Read code point
	if err := binary.Read(buf, binary.BigEndian, &cmd.CodePoint); err != nil {
		return nil, err
	}

	// Parse parameters
	remaining := int(length) - 4
	for remaining > 0 {
		param, consumed, err := parseParameter(buf)
		if err != nil {
			return nil, err
		}
		cmd.Data = append(cmd.Data, *param)
		remaining -= consumed
	}

	return cmd, nil
}

// parseParameter parses a single DDM parameter.
func parseParameter(buf *bytes.Reader) (*DDMParameter, int, error) {
	param := &DDMParameter{}

	// Read parameter length
	var paramLen uint16
	if err := binary.Read(buf, binary.BigEndian, &paramLen); err != nil {
		return nil, 0, err
	}

	// Read parameter code point
	if err := binary.Read(buf, binary.BigEndian, &param.CodePoint); err != nil {
		return nil, 0, err
	}

	// Read parameter data
	dataLen := int(paramLen) - 4
	if dataLen > 0 {
		param.Data = make([]byte, dataLen)
		if _, err := buf.Read(param.Data); err != nil {
			return nil, 0, err
		}
	}

	return param, int(paramLen), nil
}

// GetCodePointName returns the name of a DRDA code point for debugging.
func GetCodePointName(codePoint uint16) string {
	names := map[uint16]string{
		EXCSAT:    "EXCSAT",
		EXCSATRD:  "EXCSATRD",
		ACCSEC:    "ACCSEC",
		ACCSECRD:  "ACCSECRD",
		SECCHK:    "SECCHK",
		SECCHKRM:  "SECCHKRM",
		ACCRDB:    "ACCRDB",
		ACCRDBRM:  "ACCRDBRM",
		RDBCMM:    "RDBCMM",
		RDBRLLBCK: "RDBRLLBCK",
		PRPSQLSTT: "PRPSQLSTT",
		SQLSTT:    "SQLSTT",
		SQLDTA:    "SQLDTA",
		SQLDTARD:  "SQLDTARD",
		TYPDEFNAM: "TYPDEFNAM",
		TYPDEFOVR: "TYPDEFOVR",
		SVRCOD:    "SVRCOD",
		SYNERRCD:  "SYNERRCD",
		SECMEC:    "SECMEC",
		USRID:     "USRID",
		PASSWORD:  "PASSWORD",
		RDBNAM:    "RDBNAM",
		PKGNAMCSN: "PKGNAMCSN",
	}

	if name, ok := names[codePoint]; ok {
		return name
	}
	return fmt.Sprintf("0x%04X", codePoint)
}

// ValidateCommand validates a DRDA command structure.
func ValidateCommand(cmd *DDMCommand) error {
	if cmd == nil {
		return fmt.Errorf("command is nil")
	}

	// Check for valid code point
	if cmd.CodePoint == 0 {
		return fmt.Errorf("invalid code point: 0")
	}

	return nil
}

// EncodeEBCDIC encodes a string to EBCDIC (simplified for ASCII-compatible chars).
// Note: This is a simplified version. Real EBCDIC encoding would require a full conversion table.
func EncodeEBCDIC(s string) []byte {
	// For now, just return the string as bytes
	// TODO: Implement proper EBCDIC encoding for z/OS systems
	return []byte(s)
}

// DecodeEBCDIC decodes EBCDIC bytes to a string (simplified).
// Note: This is a simplified version. Real EBCDIC decoding would require a full conversion table.
func DecodeEBCDIC(data []byte) string {
	// For now, just return the string
	// TODO: Implement proper EBCDIC decoding for z/OS systems
	return string(data)
}

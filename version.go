package godb2

const (
	// Version is the current version of the go-db2 driver
	Version = "0.1.0"

	// DriverName is the name used to register the driver
	DriverName = "db2"

	// ProtocolVersion is the DRDA protocol version supported
	ProtocolVersion = "DRDA Version 5"
)

// GetVersion returns the driver version information
func GetVersion() map[string]string {
	return map[string]string{
		"driver":   DriverName,
		"version":  Version,
		"protocol": ProtocolVersion,
	}
}

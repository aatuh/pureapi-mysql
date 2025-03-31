package config

import (
	"fmt"
	"time"

	"github.com/pureapi/pureapi-core/database"
)

// Supported connection types.
const (
	TCP  = "tcp"  // TCP connection.
	Unix = "unix" // Unix socket connection.
)

// DefaultTCPConfig returns a connection Config with default  settings for TCP
// MySQL connections.
//
// Parameters:
//   - user: The MySQL username.
//   - password: The MySQL password.
//   - db: The MySQL database name.
//
// Returns:
//   - A ConnectConfig with default settings for MySQL TCP connections.
func DefaultTCPConfig(
	user string, password string, db string,
) *database.ConnectConfig {
	return &database.ConnectConfig{
		User:            user,
		Password:        password,
		Database:        db,
		ConnectionType:  TCP,
		Host:            "localhost",
		Port:            3306,
		ConnMaxLifetime: 10 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		DSNFormat:       "", // If empty, DSN() uses default string.
	}
}

// DefaultUnixConfig returns a connection Config with default settings for Unix
// socket MySQL connections.
//
// Parameters:
//   - user: The MySQL username.
//   - password: The MySQL password.
//   - db: The MySQL database name.
//   - socketDirectory: The directory where the socket file is located.
//   - socketName: The name of the socket file.
//
// Returns:
//   - A ConnectConfig with default settings for MySQL Unix socket connections.
func DefaultUnixConfig(
	user string,
	password string,
	db string,
	socketDirectory string,
	socketName string,
) *database.ConnectConfig {
	return &database.ConnectConfig{
		User:            user,
		Password:        password,
		Database:        db,
		ConnectionType:  Unix,
		SocketDirectory: socketDirectory,
		SocketName:      socketName,
		ConnMaxLifetime: 10 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		DSNFormat:       "", // If empty, DSN() uses default string.
	}
}

// DSN generates a database connection string based on the provided
// configuration. If cfg.DSNFormat is non-empty, DSN() uses that format via
// fmt.Sprintf. Else it falls back to determining DSN for known drivers.
//
// Parameters:
//   - cfg: The configuration for the database connection.
//
// Returns:
//   - *string: A pointer to the generated DSN string.
//   - error: An error if the DSN generation fails.
func DSN(cfg database.ConnectConfig) (string, error) {
	var dsn string
	// If DSNFormat is set, use it.
	if cfg.DSNFormat != "" {
		dsn = fmt.Sprintf(
			cfg.DSNFormat,
			cfg.User,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.Database,
			cfg.Parameters,
		)
		return dsn, nil
	}
	return dsnForMySQL(cfg)
}

// dsnForMySQL builds a DSN for MySQL.
func dsnForMySQL(cfg database.ConnectConfig) (string, error) {
	connType := cfg.ConnectionType
	if connType == "" {
		connType = TCP
	}
	switch connType {
	case TCP:
		return dsnForMySQLTCP(cfg)
	case Unix:
		return dsnForMySQLUnix(cfg)
	default:
		return "", fmt.Errorf(
			"dsnForMySQL: unsupported connection type: %s", connType,
		)
	}
}

// dsnForMySQLTCP builds a DSN for MySQL over TCP socket.
func dsnForMySQLTCP(cfg database.ConnectConfig) (dsn string, err error) {
	if cfg.Host == "" {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL host field")
	}
	if cfg.Port == 0 {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL port field")
	}
	if cfg.Database == "" {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL database field")
	}

	dsn = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?%s",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Parameters)
	return dsn, nil
}

// dsnForMySQLUnix builds a DSN for MySQL over Unix socket.
func dsnForMySQLUnix(cfg database.ConnectConfig) (string, error) {
	if cfg.SocketDirectory == "" {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL socket directory field")
	}
	if cfg.SocketName == "" {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL socket name field")
	}
	if cfg.Database == "" {
		return "", fmt.Errorf("dsnForMySQL: missing required MySQL database field")
	}

	return fmt.Sprintf(
		"%s:%s@unix(%s/%s)/%s?%s",
		cfg.User,
		cfg.Password,
		cfg.SocketDirectory,
		cfg.SocketName,
		cfg.Database,
		cfg.Parameters,
	), nil
}

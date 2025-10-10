package database

import (
	"auto-message-sender-insider-project/config"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/romana/rlog"
)

var DatabaseConnection *sql.DB

func ConnectDB(serverConfig *config.Config) {
	rlog.Info("connecting to db")
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		serverConfig.DBServerConfig.Host,
		serverConfig.DBServerConfig.Port,
		serverConfig.DBServerConfig.Username,
		serverConfig.DBServerConfig.Password,
		serverConfig.DBServerConfig.Database,
	)

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		rlog.Critical(fmt.Sprintf("Failed to connect to database: %v", err))
	}
	// Set connection pool properties (important for production)
	conn.SetConnMaxLifetime(time.Minute * 3) // Maximum amount of time a connection may be reused
	conn.SetMaxOpenConns(10)                 // Maximum number of open connections to the database
	conn.SetMaxIdleConns(10)                 // Maximum number of connections in the idle connection pool
	conn.Stats()

	if err := conn.Ping(); err != nil {
		rlog.Critical(fmt.Sprintf("Database ping failed: %v", err))
	}

	DatabaseConnection = conn
	rlog.Info("Successfully connected to PostgreSQL database!")
}

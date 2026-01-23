package database

import (
	"auto-message-sender-insider-project/config"
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/romana/rlog"
)

var DatabaseConnection *sql.DB

func ConnectDB(serverConfig *config.Config) error {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		serverConfig.DBServerConfig.Host,
		serverConfig.DBServerConfig.Port,
		serverConfig.DBServerConfig.Username,
		serverConfig.DBServerConfig.Password,
		serverConfig.DBServerConfig.Database,
	)
	rlog.Info("connecting to db:", dsn)

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		rlog.Critical(fmt.Sprintf("Failed to connect to database: %v", err))
		return err
	}

	if err := conn.Ping(); err != nil {
		rlog.Critical(fmt.Sprintf("Database ping failed: %v", err))
		return err
	} else {
		DatabaseConnection = conn
		rlog.Info("Successfully connected to PostgreSQL database!")
	}
	return nil
}

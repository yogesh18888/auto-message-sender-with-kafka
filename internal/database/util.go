package database

import (
	"database/sql"
	"fmt"

	"github.com/romana/rlog"
)

const createMessagesTableSQL = `CREATE TABLE IF NOT EXISTS messages (
	id SERIAL PRIMARY KEY,
	to_phone VARCHAR(20) NOT NULL,
	content VARCHAR(160) NOT NULL,
	sent BOOLEAN NOT NULL DEFAULT FALSE,
	sent_at TIMESTAMP WITH TIME ZONE NULL,
	message_id VARCHAR(100) NULL
);`

const demoInsertSQL = `INSERT INTO messages (to_phone, content, sent, sent_at, message_id)
VALUES
    ('+12345678', 'Hello, this is your first message!', false, NULL, NULL),
    ('+19876543', 'Reminder: Your appointment is tomorrow.', false, NULL, NULL),
    ('+44791112', 'Promo: Get 20%% off on your next purchase!', false, NULL, NULL),
    ('+90555123', 'Your OTP code is 123456.', false, NULL, NULL),
    ('+55119876', 'Thanks for signing up!', false, NULL, NULL);
`

func LoadDemoData(db *sql.DB) error {
	rlog.Info("Checking DB connection before loading demo data...")

	// 1. Verify connection is alive
	if err := db.Ping(); err != nil {
		return fmt.Errorf("database connection not available: %v", err)
	}

	// 2. Check if `messages` table exists
	var exists bool
	err := db.QueryRow(`SELECT EXISTS (
        SELECT 1 FROM information_schema.tables
        WHERE table_schema = 'public' AND table_name = 'messages'
    )`).Scan(&exists)

	if err != nil {
		return fmt.Errorf("error checking table existence: %v", err)
	}
	if !exists {
		rlog.Warn("Table 'messages' does not exist — creating it...")
		if _, err := db.Exec(createMessagesTableSQL); err != nil {
			return fmt.Errorf("failed to create 'messages' table: %v", err)
		}
		rlog.Info("Table 'messages' created successfully.")
	} else {
		rlog.Info("Table 'messages' already exists.")
	}

	// 3. Optional: avoid duplicate demo data
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM messages`).Scan(&count)
	if err != nil {
		return fmt.Errorf("error counting messages: %v", err)
	}
	if count > 0 {
		return fmt.Errorf("messages table already has data - skipping demo insert")
	}

	// 4. Insert demo data
	rlog.Info("Inserting demo data into messages table...")
	if _, err := db.Exec(demoInsertSQL); err != nil {
		return fmt.Errorf("failed to insert demo messages: %v", err)
	}
	rlog.Info("Demo messages inserted successfully")
	return nil
}

package database

import (
	"fmt"
	"log"

	"github.com/marcelgrundig/Food/shared"
)

type MigrationStatus struct {
	TableName      string
	Exists         bool
	ColumnCount    int
	HasUUIDSupport bool
}

func MigrateStatus() error {
	db, err := shared.NewPostgres()
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Check UUID extension
	var uuidExists bool
	err = db.Raw(`
		SELECT EXISTS(
			SELECT 1 FROM pg_extension WHERE extname = 'uuid-ossp'
		);
	`).Scan(&uuidExists).Error
	if err != nil {
		return fmt.Errorf("failed to check UUID extension: %w", err)
	}

	log.Println("=== MIGRATION STATUS ===")
	log.Printf("UUID Extension: %v", getStatusSymbol(uuidExists))

	// Get list of tables
	var tables []string
	err = db.Raw(`
		SELECT tablename 
		FROM pg_tables 
		WHERE schemaname = 'public'
		ORDER BY tablename;
	`).Scan(&tables).Error
	if err != nil {
		return fmt.Errorf("failed to get tables: %w", err)
	}

	if len(tables) == 0 {
		log.Println("\nNo tables found. Database appears to be empty.")
		return nil
	}

	log.Printf("Tables found: %d", len(tables))
	for _, table := range tables {
		var columnCount int64
		db.Raw(`
			SELECT COUNT(*) 
			FROM information_schema.columns 
			WHERE table_schema = 'public' AND table_name = ?;
		`, table).Scan(&columnCount)

		log.Printf("- %s (%d columns)", table, columnCount)
	}

	log.Println("=== END STATUS ===")
	return nil
}

func getStatusSymbol(status bool) string {
	if status {
		return "✓ Installed"
	}
	return "✗ Not Installed"
}

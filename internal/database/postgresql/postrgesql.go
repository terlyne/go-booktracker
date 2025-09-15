package postgresql

import (
	"fmt"

	"github.com/terlyne/go-booktracker/internal/config"
	"github.com/terlyne/go-booktracker/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type PostgresDB struct {
	*gorm.DB
}

func Init(cfg *config.Config) (*PostgresDB, error) {
	var postgresDB *PostgresDB

	dsn := fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Username, cfg.Database.DBName, cfg.Database.Password, cfg.Database.SSLMode)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	postgresDB = &PostgresDB{db}

	// migrate tables
	if err := postgresDB.MigrateTables(); err != nil {
		return nil, err
	}

	return &PostgresDB{DB: db}, nil
}

func (db *PostgresDB) MigrateTables() error {
	// migrate models
	if err := db.AutoMigrate(
		&models.Book{},
		&models.Publisher{},
		// will be here another models
	); err != nil {
		return fmt.Errorf("failed to migrate tables: %w", err)
	}

	return nil
}

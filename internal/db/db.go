package db

import (
	"github.com/matheus/wrdl/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Init(dbPath string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Auto migrate all models
	err = db.AutoMigrate(
		&models.User{},
		&models.Language{},
		&models.Word{},
		&models.Example{},
		&models.Translation{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}

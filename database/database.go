// Package database provide access to database
package database

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"log"

	"golang.org/x/crypto/argon2"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type GormDatabase struct{ DB *gorm.DB }

// New initializes the database based on the provided dialect string
func New(dialect, dsn string) (*GormDatabase, error) {
	var db *gorm.DB
	var err error

	// The Smart Translator swaps its engine here
	switch dialect {
	case "postgres":
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	case "sqlite":
		db, err = gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	default:
		log.Fatalf("Unsupported dialect: %s", dialect)
	}

	if err != nil {
		return nil, err
	}

	// AutoMigrate synchronizes your Go structs with the database schema automatically
	log.Println("Migrating database schema...")
	err = db.AutoMigrate(
		User{},
		UserCredentials{},
	)

	return &GormDatabase{DB: db}, err
}

func (d *GormDatabase) Close() error {
	db, err := d.DB.DB()
	if err != nil {
		return fmt.Errorf("getting the underlying database: %v", err)
	}

	if err := db.Close(); err != nil {
		return fmt.Errorf("closing database failed: %v", err)
	}

	return nil
}

const (
	passwordSaltLength = 16
	passwordKeyLength  = 32
	passwordTime       = 1
	passwordMemory     = 64 << 10 // 64 MB
	passwordThreads    = 4
)

func hashPassword(password string) ([]byte, []byte, error) {
	salt := make([]byte, passwordSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return nil, nil, err
	}

	hash := argon2.IDKey([]byte(password), salt, passwordTime, passwordMemory, passwordThreads, passwordKeyLength)

	return salt, hash, nil
}

func verifyPassword(password string, salt []byte, expectedHash []byte) bool {
	newHash := argon2.IDKey([]byte(password), salt, passwordTime, passwordMemory, passwordThreads, passwordKeyLength)
	return subtle.ConstantTimeCompare(newHash, expectedHash) == 1
}

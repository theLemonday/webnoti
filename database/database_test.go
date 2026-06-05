package database

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/gorm"
)

func addTestUsers(t *testing.T, db *GormDatabase, users *[]User) {
	ctx := context.Background()
	if err := gorm.G[User](db.DB).CreateInBatches(ctx, users, len(*users)); err != nil {
		t.Fatalf("Failed to create initial users: %v", err)
	}
}

func NewDatabaseTestSuite(t *testing.T, dsn string) *GormDatabase {
	if dsn == "" {
		dsn = "file::inmemory:?cache=shared"
	}

	db, err := New("sqlite", dsn)
	if err != nil {
		t.Fatalf("Failed to open sqlite test database: %v", err)
	}

	return db
}

type DatabaseSuite struct {
	db     *GormDatabase
	tmpDir string
}

func NewDatabaseSuite(t *testing.T) *DatabaseSuite {
	s := DatabaseSuite{}
	s.tmpDir = t.TempDir()

	db, err := New("sqlite", filepath.Join(s.tmpDir, "testdb.db"))
	if err != nil {
		t.Fatalf("Failed to open test sqlite database: %s", err)
	}
	s.db = db

	return &s
}

func (s *DatabaseSuite) Cleanup() {
	s.db.Close()
	filepath.Clean(s.tmpDir)
}

package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

var ErrUsernameTaken = errors.New("this username is already taken")

type User struct {
	ID       string `gorm:"type:varchar(36);primaryKey"`
	Username string `gorm:"type:varchar(100);uniqueIndex;not null"`
	IsAdmin  bool   `gorm:"default:false;not null"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type UserCredentials struct {
	ID     string `gorm:"type:varchar(36);primaryKey"`
	UserID string `gorm:"type:varchar(36);not null;uniqueIndex"`

	HashedPassword []byte `gorm:"not null"` // Stores the salt and hash at the same column
	Salt           []byte `gorm:"-"`
	Hash           []byte `gorm:"-"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// BeforeSave automatically consolidates the salt and hash into a single HashedPassword database column
func (u *UserCredentials) BeforeSave(tx *gorm.DB) error {
	if len(u.Salt) != passwordSaltLength {
		return fmt.Errorf("database safety: invalid salt size (%d), expected %d", len(u.Salt), passwordSaltLength)
	}

	if len(u.Hash) == 0 {
		return fmt.Errorf("database safety: hash cannot be empty")
	}

	u.HashedPassword = append(u.Salt, u.Hash...)

	return nil
}

func (u *UserCredentials) AfterFind(tx *gorm.DB) error {
	if len(u.HashedPassword) <= passwordSaltLength {
		return fmt.Errorf("data corruption: stored password data is too short")
	}

	u.Salt = u.HashedPassword[:passwordSaltLength]
	u.Hash = u.HashedPassword[passwordSaltLength:]

	return nil
}

func (d *GormDatabase) ListUsers(ctx context.Context) ([]*User, error) {
	users, err := gorm.G[*User](d.DB).Find(ctx)

	return users, err
}

func (d *GormDatabase) GetUserByID(ctx context.Context, id string) (*User, error) {
	user, err := gorm.G[*User](d.DB).Where("id = ?", id).First(ctx)

	return user, err
}

func (d *GormDatabase) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	user, err := gorm.G[*User](d.DB).Where("username = ?", username).First(ctx)

	return user, err
}

func (d *GormDatabase) DeleteUserByID(ctx context.Context, id string) (int, error) {
	count, err := gorm.G[*User](d.DB).Where("id = ?", id).Delete(ctx)
	return count, err
}

func (d *GormDatabase) DeleteUserByUsername(ctx context.Context, username string) (int, error) {
	count, err := gorm.G[*User](d.DB).Where("username = ?", username).Delete(ctx)
	return count, err
}

func (d *GormDatabase) CreateUser(ctx context.Context, username, password string, isAdmin bool) (*User, error) {
	userID, err := GenerateID()
	if err != nil {
		return nil, fmt.Errorf("generating user id: %w", err)
	}
	user := User{ID: userID, Username: username, IsAdmin: isAdmin}

	salt, hash, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("generating hash for password: %w", err)
	}
	id, err := GenerateID()
	if err != nil {
		return nil, fmt.Errorf("generating user id: %w", err)
	}
	userCreds := UserCredentials{ID: id, UserID: userID, Salt: salt, Hash: hash}

	if err := d.DB.Transaction(func(tx *gorm.DB) error {
		if err := gorm.G[User](tx).Create(ctx, &user); err != nil {
			return fmt.Errorf("creating user: %w", err)
		}

		if err := gorm.G[UserCredentials](tx).Create(ctx, &userCreds); err != nil {
			return fmt.Errorf("creating user credentials: %w", err)
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &user, nil
}

func (d *GormDatabase) IsUsernameAvailable(ctx context.Context, username string) (bool, error) {
	count, err := gorm.G[User](d.DB).Where("username = ?", username).Count(ctx, "username")
	if err != nil {
		return false, err
	}

	return count == 0, nil
}

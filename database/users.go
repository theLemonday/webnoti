package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrUsernameTaken = errors.New("this username is already taken")

type UserRole string

const (
	RootUserRole   UserRole = "root"
	AdminUserRole  UserRole = "admin"
	NormalUserRole UserRole = "user"
)

type User struct {
	ID       string   `gorm:"type:varchar(36);primaryKey"`
	Username string   `gorm:"type:varchar(100);uniqueIndex;not null"`
	Role     UserRole `gorm:"type:varchar(25);default:'user'"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type UserCredentials struct {
	ID     string `gorm:"type:varchar(36);primaryKey"`
	UserID string `gorm:"type:varchar(36);not null;uniqueIndex"`

	HashedPassword []byte `gorm:"not null"` // Stores the salt and hash at the same column
	PlainPassword  []byte `gorm:"-"`

	CreatedAt time.Time `gorm:"autoCreateTime"`
}

// BeforeSave automatically consolidates the salt and hash into a single HashedPassword database column
func (u *UserCredentials) BeforeSave(tx *gorm.DB) error {
	hashedPassword, err := bcrypt.GenerateFromPassword(u.PlainPassword, bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.HashedPassword = hashedPassword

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

func (d *GormDatabase) CreateUser(ctx context.Context, username, password string, role UserRole) (*User, error) {
	userID, err := GenerateID()
	if err != nil {
		return nil, fmt.Errorf("generating user id: %w", err)
	}
	user := User{ID: userID, Username: username, Role: role}

	id, err := GenerateID()
	if err != nil {
		return nil, fmt.Errorf("generating user id: %w", err)
	}
	userCreds := UserCredentials{ID: id, UserID: userID, PlainPassword: []byte(password)}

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

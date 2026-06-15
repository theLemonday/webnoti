package database

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestCreateUser(t *testing.T) {
	users := []User{
		{ID: "01", Username: "admin01", Role: "admin"},
		{ID: "02", Username: "user02"},
	}

	// 1. Define the table data first, adding the exact expected outcomes
	tests := []struct {
		name          string
		username      string
		password      string
		expectedError bool
		expectedCreds int64 // We add exactly how many credentials should exist AFTER this test
	}{
		{
			name:          "Happy Path: Successful Creation",
			username:      "new_user",
			password:      "new_user",
			expectedError: false,
			expectedCreds: 1, // 0 initial + 1 new
		},
		{
			name:          "Database Error Path: Duplicate Username triggers Rollback",
			username:      "admin01", // This matches the seeded data
			password:      "existing_user",
			expectedError: true,
			expectedCreds: 0, // Transaction aborts, so 0 new credentials added
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// 1. Generate a unique name for this specific test run
			dbName := uuid.Must(uuid.NewV7()).String()

			// 2. Inject it into the DSN.
			// By giving it a specific name, the connection pool stays stable,
			// but it is totally isolated from other tests.
			dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", dbName)
			// 2. THE CLEAN ROOM: Initialize the DB INSIDE the sub-test
			// This guarantees absolute isolation for every single test scenario
			db := NewDatabaseTestSuite(t, dsn)

			// 3. Seed the baseline data for this specific run
			addTestUsers(t, db, &users)

			// 4. Act: Execute the function
			_, err := db.CreateUser(context.Background(), tc.username, tc.password, NormalUserRole)

			// 5. Assert: The absolute XOR error check
			if (err != nil) != tc.expectedError {
				t.Fatalf("expected error: %v, got error: %v", tc.expectedError, err)
			}

			// 6. Assert: Verify the exact credential count for this specific scenario
			var count int64
			db.DB.Model(&UserCredentials{}).Count(&count)

			if count != tc.expectedCreds {
				t.Errorf("expected %d credential records, got %d", tc.expectedCreds, count)
			}
		})
	}
}

func TestListUsers(t *testing.T) {
	users := []User{
		{ID: "01", Username: "admin01", Role: AdminUserRole},
		{ID: "02", Username: "user02", Role: NormalUserRole},
		{ID: "03", Username: "user03"},
	}

	db := NewDatabaseSuite(t)
	addTestUsers(t, db.db, &users)

	t.Run("success", func(t *testing.T) {
		resultUsers, err := db.db.ListUsers(context.Background())
		if err != nil {
			t.Errorf("Failed list users: %v", err)
		}
		if len(resultUsers) != len(users) {
			t.Errorf("expected %d users, got %d", len(resultUsers), len(users))
		}

		if role := resultUsers[len(resultUsers)-1].Role; role != NormalUserRole {
			t.Errorf("expected user role: 'user', got %s", role)
		}
	})
}

func assertDeletion(t *testing.T, err error, expectedError bool, actualCount, expectedCount int) {
	t.Helper() // Keeps your error stack traces clean!

	// The absolute XOR error check we discussed previously
	if (err != nil) != expectedError {
		t.Fatalf("expected error: %v, got error: %v", expectedError, err)
	}

	if actualCount != expectedCount {
		t.Errorf("expected %d deleted records, got %d", expectedCount, actualCount)
	}
}

func TestDeleteUserByID(t *testing.T) {
	// Sub-test 1: The Happy Path
	t.Run("Successfully deletes an existing user", func(t *testing.T) {
		suite := NewDatabaseSuite(t) // Clean Room A

		baseUser := []User{{ID: "01", Username: "target_user", Role: AdminUserRole}}
		addTestUsers(t, suite.db, &baseUser)

		count, err := suite.db.DeleteUserByID(context.Background(), "01")

		// Expected: No error, exactly 1 row affected
		assertDeletion(t, err, false, count, 1)
	})

	// Sub-test 2: The Empty Lot
	t.Run("Returns 0 count safely when user does not exist", func(t *testing.T) {
		suite := NewDatabaseSuite(t) // Clean Room B (Completely isolated)

		baseUser := []User{{ID: "01", Username: "target_user", Role: AdminUserRole}}
		addTestUsers(t, suite.db, &baseUser)

		// Act: Try to delete an ID that is NOT in the database
		count, err := suite.db.DeleteUserByID(context.Background(), "ghost-id-999")

		// Expected: NO ERROR (false), exactly 0 rows affected
		assertDeletion(t, err, false, count, 0)
	})
}

func TestDeleteUserByUsername(t *testing.T) {
	// Sub-test 1: The Happy Path
	t.Run("Successfully deletes an existing user", func(t *testing.T) {
		suite := NewDatabaseSuite(t) // Clean Room A

		baseUsers := []User{
			{ID: "01", Username: "safe_user", Role: AdminUserRole},
			{ID: "02", Username: "target_user", Role: AdminUserRole},
		}
		addTestUsers(t, suite.db, &baseUsers)

		count, err := suite.db.DeleteUserByUsername(context.Background(), "target_user")

		assertDeletion(t, err, false, count, 1)
	})

	// Sub-test 2: The Empty Lot
	t.Run("Returns 0 count safely when username does not exist", func(t *testing.T) {
		suite := NewDatabaseSuite(t) // Clean Room B

		baseUsers := []User{
			{ID: "01", Username: "safe_user", Role: AdminUserRole},
		}
		addTestUsers(t, suite.db, &baseUsers)

		// Act: Try to delete a username that is NOT in the database
		count, err := suite.db.DeleteUserByUsername(context.Background(), "ghost_username")

		// Expected: NO ERROR (false), exactly 0 rows affected
		assertDeletion(t, err, false, count, 0)

		// Secondary check: Ensure "safe_user" was not accidentally deleted
		var remaining int64
		suite.db.DB.Model(&User{}).Count(&remaining)
		if remaining != 1 {
			t.Errorf("expected safe_user to remain, but database count is %d", remaining)
		}
	})
}

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSQLUserRepository_RegisterUser(t *testing.T) {
	defer cleanupTestSchema(t)

	repo := NewSQLUserRepository(testDB)

	err := repo.RegisterUser("John", "john@doe.com", "testpassword")
	assert.NoError(t, err)

	user, err := repo.GetUserByEmail("john@doe.com")
	assert.NoError(t, err)
	assert.NotNil(t, user)
}

func TestSQLUserRepository_RegisterUser_DuplicateEmail(t *testing.T) {
	defer cleanupTestSchema(t)
	repo := NewSQLUserRepository(testDB)

	err := repo.RegisterUser("John", "john@doe.com", "testpassword")
	assert.NoError(t, err)

	err = repo.RegisterUser("John", "john@doe.com", "testpassword")
	assert.Error(t, err)
}

func TestSQLUserRepository_Authenticate_Success(t *testing.T) {
	defer cleanupTestSchema(t)
	repo := NewSQLUserRepository(testDB)

	err := repo.RegisterUser("John", "john@doe.com", "testpassword")
	assert.NoError(t, err)

	_, err = repo.Authenticate("john@doe.com", "testpassword")
	assert.NoError(t, err)
}

func TestSQLUserRepository_Authenticate_Failure(t *testing.T) {
	defer cleanupTestSchema(t)
	repo := NewSQLUserRepository(testDB)

	err := repo.RegisterUser("John", "john@doe.com", "testpassword")
	assert.NoError(t, err)

	_, err = repo.Authenticate("john@doe.com", "wrongpassword")
	assert.Error(t, err)
	assert.Equal(t, ErrInvalidCredential, err)
}

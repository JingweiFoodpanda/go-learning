package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogin_GET_NotAuthenticated(t *testing.T) {
	defer cleanupTestSchema(t)

	handler := testApp.session.Enable(testApp.authenticate(http.HandlerFunc(testApp.login)))
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestLogin_POST_ValidCredentials(t *testing.T) {
	defer cleanupTestSchema(t)

	err := testApp.userRepo.RegisterUser(
		"login",
		"login@test.com",
		"testpassword")
	assert.NoError(t, err)

	handler := testApp.session.Enable(testApp.authenticate(http.HandlerFunc(testApp.loginPost)))

	formData := "email=login@test.com&password=testpassword"
	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(formData))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/submit", w.Header().Get("Location"))
}

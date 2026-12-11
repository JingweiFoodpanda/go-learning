package main

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLogger(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	buf := new(bytes.Buffer)
	testApp.infoLog = log.New(buf, "", 0)
	handler := testApp.logger(testHandler)
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.NotNil(t, "OK", w.Body.String())
	assert.Contains(t, buf.String(), "HTTP/1.1 GET /test")
}

func TestRecover(t *testing.T) {
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	})

	handler := testApp.recover(panicHandler)
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, "Internal Server Error\n", w.Body.String())
}

func TestRequireAuth_Success(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("protected"))
	})

	handler := testApp.requireAuth(testHandler)
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req = req.WithContext(context.WithValue(req.Context(), contextAuthKey, true))
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "protected", w.Body.String())
}

func TestRequireAuth_Failure(t *testing.T) {
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("protected"))
	})

	handler := testApp.requireAuth(testHandler)
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusSeeOther, w.Code)
	assert.Equal(t, "/login?redirectTo=/test", w.Header().Get("Location"))
}

func TestAuthenticate_Valid(t *testing.T) {
	defer cleanupTestSchema(t)

	err := testApp.userRepo.RegisterUser("user", "user@test.com", "testpassword")
	assert.NoError(t, err)

	setupHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testApp.session.Put(r, loggedInUserKey, "user@test.com")
		w.WriteHeader(http.StatusOK)
	})

	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.True(t, testApp.isAuthenticated(r))
		user := testApp.getUserFromContext(r.Context())
		assert.Equal(t, "user@test.com", user.Email)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	handler := testApp.session.Enable(setupHandler)
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	testChain := testApp.session.Enable(testApp.authenticate(testHandler))
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	if cookies := w1.Result().Cookies(); len(cookies) > 0 {
		for _, cookie := range cookies {
			req2.AddCookie(cookie)
		}
	}

	w2 := httptest.NewRecorder()
	testChain.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)
	assert.Equal(t, "OK", w2.Body.String())
}

package api

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"FinalWork/pkg/db"

	"github.com/golang-jwt/jwt/v5"
)

func TestReviewHTTPStatuses(t *testing.T) {
	if err := db.Init(filepath.Join(t.TempDir(), "scheduler.db")); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	}()
	password = "local-test-password"
	defer func() { password = "" }()

	cases := []struct {
		handler http.HandlerFunc
		method  string
		path    string
		body    string
		status  int
	}{
		{tasksHandler, http.MethodPost, "/api/tasks", "", http.StatusMethodNotAllowed},
		{nextDayHandler, http.MethodPost, "/api/nextdate", "", http.StatusMethodNotAllowed},
		{taskHandler, http.MethodPost, "/api/task", `{}`, http.StatusBadRequest},
		{taskHandler, http.MethodGet, "/api/task", "", http.StatusBadRequest},
		{taskHandler, http.MethodGet, "/api/task?id=12345", "", http.StatusNotFound},
		{taskHandler, http.MethodPut, "/api/task", `{"id":"12345","title":"test"}`, http.StatusNotFound},
		{taskHandler, http.MethodDelete, "/api/task?id=12345", "", http.StatusNotFound},
		{doneTaskHandler, http.MethodPost, "/api/task/done?id=12345", "", http.StatusNotFound},
		{signInHandler, http.MethodPost, "/api/signin", `{"password":"wrong"}`, http.StatusUnauthorized},
		{auth(taskHandler), http.MethodGet, "/api/task?id=12345", "", http.StatusUnauthorized},
		{tasksHandler, http.MethodGet, "/api/tasks", "", http.StatusOK},
	}

	for _, c := range cases {
		r := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		w := httptest.NewRecorder()
		c.handler(w, r)
		if w.Code != c.status {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, w.Code, c.status)
		}
	}
}

func TestReviewTokenExpiration(t *testing.T) {
	allowTestToken = false
	jwtKey = []byte("local-unit-test-key-for-signing-only")
	hashKey = []byte("local-unit-test-key-for-hashing-only")
	defer func() {
		jwtKey = nil
		hashKey = nil
		allowTestToken = false
	}()

	pass := "local-test-password"
	signed, err := createToken(pass)
	if err != nil {
		t.Fatal(err)
	}
	if !validateToken(signed, pass) || validateToken(signed, "wrong") {
		t.Fatal("incorrect password hash validation")
	}

	claims := jwt.MapClaims{"password_hash": hashPassword(pass)}
	noExpiration, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	if validateToken(noExpiration, pass) {
		t.Fatal("token without exp accepted outside test mode")
	}
	allowTestToken = true
	if !validateToken(noExpiration, pass) {
		t.Fatal("test token rejected")
	}

	claims["exp"] = time.Now().Add(-time.Hour).Unix()
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	if validateToken(expired, pass) {
		t.Fatal("expired token accepted")
	}
}

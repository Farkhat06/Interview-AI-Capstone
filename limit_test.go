package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

// NFR-06: 5 failed logins in 15 minutes block further attempts for that account.
func TestFailedLoginsBlockAccount(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "db.json"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	s := &server{store: store, ai: &Evaluator{}}
	s.logins.now = func() time.Time { return now }
	ts := httptest.NewServer(s.routes())
	defer ts.Close()
	c := newStudent()
	for _, email := range []string{"x@example.com", "y@example.com"} {
		call(t, c, "POST", ts.URL+"/api/auth/register", map[string]string{"name": "X", "email": email, "password": "Strong#pass1"}, nil)
	}
	login := func(email, pw string) int {
		return call(t, c, "POST", ts.URL+"/api/auth/login", map[string]string{"email": email, "password": pw}, nil)
	}

	for i := range maxFailedLogins {
		if code := login("x@example.com", "wrong#pass1"); code != http.StatusUnauthorized {
			t.Fatalf("failed login %d: %d, want 401", i+1, code)
		}
	}
	// Even the right password is refused now, and capital letters do not help.
	if code := login("X@example.com", "Strong#pass1"); code != http.StatusTooManyRequests {
		t.Errorf("login after 5 failures: %d, want 429", code)
	}
	if code := login("y@example.com", "Strong#pass1"); code != 200 {
		t.Errorf("another account: %d, want 200", code)
	}
	now = now.Add(loginWindow)
	if code := login("x@example.com", "Strong#pass1"); code != 200 {
		t.Errorf("login 15 minutes later: %d, want 200", code)
	}
}

// A correct login clears the counter.
func TestLoginResetsFailures(t *testing.T) {
	var l loginLimiter
	for range maxFailedLogins - 1 {
		l.fail("a@example.com")
	}
	l.reset("A@example.com")
	l.fail("a@example.com")
	if l.blocked("a@example.com") {
		t.Error("blocked after one failure since the last good login")
	}
}

package main

import (
	"strings"
	"sync"
	"time"
)

// After maxFailedLogins wrong passwords within loginWindow, an account cannot
// be logged in to until the oldest of those failures is loginWindow old (NFR-06).
const (
	maxFailedLogins = 5
	loginWindow     = 15 * time.Minute
)

// loginLimiter remembers the times of recent failed logins for each email.
// It lives in memory, so a restart clears it.
type loginLimiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
	now   func() time.Time // replaced in tests; nil means time.Now
}

func (l *loginLimiter) time() time.Time {
	if l.now != nil {
		return l.now()
	}
	return time.Now()
}

// recent drops failures older than loginWindow and returns the rest.
// The caller holds the lock.
func (l *loginLimiter) recent(email string) []time.Time {
	list := l.fails[email]
	for len(list) > 0 && l.time().Sub(list[0]) >= loginWindow {
		list = list[1:]
	}
	if len(list) == 0 {
		delete(l.fails, email)
	} else {
		l.fails[email] = list
	}
	return list
}

func (l *loginLimiter) blocked(email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(strings.ToLower(email))) >= maxFailedLogins
}

func (l *loginLimiter) fail(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fails == nil {
		l.fails = map[string][]time.Time{}
	}
	// Forget old entries for other emails, so the map cannot grow forever.
	for e := range l.fails {
		l.recent(e)
	}
	email = strings.ToLower(email)
	l.fails[email] = append(l.fails[email], l.time())
}

func (l *loginLimiter) reset(email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, strings.ToLower(email))
}

package main

import (
	"strings"
	"sync"
	"time"
)

const (
	loginRateWindow  = time.Minute
	maxLoginAttempts = 5
	maxLoginKeys     = 10000
)

type loginAttempt struct {
	started time.Time
	count   int
}

type loginRateLimiter struct {
	mu          sync.Mutex
	attempts    map[string]loginAttempt
	lastCleanup time.Time
}

func newLoginRateLimiter() *loginRateLimiter {
	return &loginRateLimiter{
		attempts:    make(map[string]loginAttempt),
		lastCleanup: time.Now(),
	}
}

func (l *loginRateLimiter) allow(key string) bool {
	if l == nil {
		return true
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastCleanup) >= loginRateWindow {
		for candidate, attempt := range l.attempts {
			if now.Sub(attempt.started) >= loginRateWindow {
				delete(l.attempts, candidate)
			}
		}
		l.lastCleanup = now
	}
	attempt, ok := l.attempts[key]
	if ok && now.Sub(attempt.started) >= loginRateWindow {
		delete(l.attempts, key)
		ok = false
	}
	if !ok {
		if len(l.attempts) >= maxLoginKeys {
			oldestKey := ""
			var oldest time.Time
			for candidate, candidateAttempt := range l.attempts {
				if oldestKey == "" || candidateAttempt.started.Before(oldest) {
					oldestKey = candidate
					oldest = candidateAttempt.started
				}
			}
			delete(l.attempts, oldestKey)
		}
		l.attempts[key] = loginAttempt{started: now, count: 1}
		return true
	}
	if attempt.count >= maxLoginAttempts {
		return false
	}
	attempt.count++
	l.attempts[key] = attempt
	return true
}

func (l *loginRateLimiter) reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	delete(l.attempts, key)
	l.mu.Unlock()
}

func loginRateKey(username, remoteAddr string) string {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return "ip:" + remoteAddr
	}
	return "user:" + username
}

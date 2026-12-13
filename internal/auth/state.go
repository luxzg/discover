package auth

import (
	"crypto/subtle"
	"strings"
	"sync"
	"time"
)

const (
	maxAttempts = 4096
	maxSessions = 256
	loginWindow = 5 * time.Minute
)

type attempt struct {
	Fails                     int
	WindowStart, BlockedUntil time.Time
}

type session struct {
	ExpiresAt time.Time
	CSRFToken string
}

// Each role has its own state. The peer address limits login attempts only;
// authenticated readers may switch networks without losing their sessions.
type sessionState struct {
	mu        sync.Mutex
	ttl       time.Duration
	sessions  map[string]session
	attempts  map[string]attempt
	nextSweep time.Time
}

func newState(ttl time.Duration) sessionState {
	return sessionState{ttl: ttl, sessions: make(map[string]session), attempts: make(map[string]attempt)}
}

func (a attempt) expired(now time.Time) bool {
	if !a.BlockedUntil.IsZero() {
		return !now.Before(a.BlockedUntil)
	}
	return now.Sub(a.WindowStart) >= loginWindow
}

func (g *sessionState) authenticate(ip string, valid func() bool, denied, blocked error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if !now.Before(g.nextSweep) {
		for key, a := range g.attempts {
			if a.expired(now) {
				delete(g.attempts, key)
			}
		}
		g.nextSweep = now.Add(time.Minute)
	}
	a, ok := g.attempts[ip]
	if !ok && len(g.attempts) >= maxAttempts {
		return blocked
	}
	if now.Before(a.BlockedUntil) {
		return blocked
	}
	if valid() {
		delete(g.attempts, ip)
		return nil
	}
	if !ok || a.expired(now) {
		a = attempt{WindowStart: now}
	}
	a.Fails++
	if a.Fails >= 5 {
		a.BlockedUntil = now.Add(10 * time.Minute)
	}
	g.attempts[ip] = a
	return denied
}

func (g *sessionState) NewSession(_ string, ttl time.Duration) (string, time.Time, error) {
	if ttl <= 0 {
		ttl = g.ttl
	}
	token, err := newRandomToken(32)
	if err != nil {
		return "", time.Time{}, err
	}
	csrf, err := newRandomToken(24)
	if err != nil {
		return "", time.Time{}, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	var oldest string
	for key, s := range g.sessions {
		if !now.Before(s.ExpiresAt) {
			delete(g.sessions, key)
		} else if oldest == "" || s.ExpiresAt.Before(g.sessions[oldest].ExpiresAt) {
			oldest = key
		}
	}
	if len(g.sessions) >= maxSessions {
		delete(g.sessions, oldest)
	}
	expires := now.Add(ttl)
	g.sessions[token] = session{ExpiresAt: expires, CSRFToken: csrf}
	return token, expires, nil
}

func (g *sessionState) DeleteSession(token string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.sessions, token)
}

func (g *sessionState) lookup(token string, renew bool) (string, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	s, ok := g.sessions[token]
	now := time.Now()
	if !ok || !now.Before(s.ExpiresAt) {
		delete(g.sessions, token)
		return "", false
	}
	if renew {
		s.ExpiresAt = now.Add(g.ttl)
		g.sessions[token] = s
	}
	return s.CSRFToken, true
}

func (g *sessionState) active(token string) bool {
	_, ok := g.lookup(token, false)
	return ok
}

func (g *sessionState) ValidateSession(token, _ string) bool {
	_, ok := g.lookup(token, true)
	return ok
}

func (g *sessionState) SessionCSRF(token, _ string) (string, bool) {
	return g.lookup(token, false)
}

func (g *sessionState) ValidateCSRF(token, remoteAddr, provided string) bool {
	expected, ok := g.SessionCSRF(token, remoteAddr)
	return ok && subtle.ConstantTimeCompare([]byte(strings.TrimSpace(provided)), []byte(expected)) == 1
}

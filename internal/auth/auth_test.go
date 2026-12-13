package auth

import (
	"fmt"
	"testing"
	"time"
)

func TestBoundedLoginAndIdleExpiry(t *testing.T) {
	g, _ := New("secret", []string{})
	u, _ := NewUserGuard("reader", "secret")
	const ip = "192.0.2.1"
	outcomes := make(chan error, 20)
	for i := 0; i < 20; i++ {
		go func() { outcomes <- g.ValidateSecret("wrong", ip) }()
	}
	denied := 0
	for i := 0; i < 20; i++ {
		if <-outcomes == ErrUnauthorized {
			denied++
		}
	}
	if denied != 5 || g.ValidateSecret("secret", ip) != ErrBlocked || u.ValidateCredentials("reader", "secret", ip) != nil {
		t.Fatal("login limit or role isolation", denied)
	}
	for i := 0; i < maxAttempts; i++ {
		g.ValidateSecret("wrong", fmt.Sprintf("2001:db8::%x", i))
	}
	if len(g.attempts) != maxAttempts {
		t.Fatal("unbounded attempts")
	}
	g.attempts[ip] = attempt{BlockedUntil: time.Now().Add(-time.Second)}
	if g.ValidateSecret("secret", ip) != nil {
		t.Fatal("expired block")
	}
	for i := 0; i <= maxSessions; i++ {
		token, expires, err := g.NewSession(ip, time.Hour)
		if err != nil || !g.active(token) || !g.sessions[token].ExpiresAt.Equal(expires) {
			t.Fatal("passive renewal or invalid token")
		}
	}
	if len(g.sessions) != maxSessions {
		t.Fatal("session bound")
	}
}

func TestCIDRsFailClosed(t *testing.T) {
	for _, cidrs := range [][]string{nil, {"wrong"}, {"127.0.0.1/32", "wrong"}} {
		if _, err := New("test-secret", cidrs); err == nil {
			t.Fatalf("accepted %v", cidrs)
		}
	}
	g, err := New("test-secret", []string{"10.0.0.0/8"})
	if err != nil {
		t.Fatal(err)
	}
	if g.AllowRemote("192.0.2.1:80") || !g.AllowRemote("10.1.2.3:80") {
		t.Fatal("CIDR boundary")
	}
}
func TestSlidingSessionAndCSRF(t *testing.T) {
	g, _ := New("test-secret", []string{})
	token, _, err := g.NewSession("10.0.0.1:80", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	csrf, ok := g.SessionCSRF(token, "10.0.0.1:80")
	if !ok {
		t.Fatal("no csrf")
	}
	if !g.ValidateSession(token, "10.0.0.2:80") || !g.ValidateCSRF(token, "10.0.0.2:80", csrf) || g.ValidateCSRF(token, "10.0.0.2:80", "wrong") {
		t.Fatal("session/CSRF")
	}
	g.mu.Lock()
	s := g.sessions[token]
	s.ExpiresAt = time.Now().Add(-time.Second)
	g.sessions[token] = s
	g.mu.Unlock()
	if g.ValidateSession(token, "10.0.0.2:80") {
		t.Fatal("expired session resurrected")
	}
}

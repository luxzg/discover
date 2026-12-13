package auth

import (
	"crypto/subtle"
	"errors"
	"strings"
	"time"
)

const UserSessionCookieName = "discover_user_session"
const defaultUserSessionTTL = 90 * 24 * time.Hour

type UserGuard struct {
	username string
	secret   []byte

	sessionState
}

var (
	ErrUserBlocked      = errors.New("too many failed sign-in attempts; try again later")
	ErrUserUnauthorized = errors.New("invalid credentials")
)

func NewUserGuard(username, secret string) (*UserGuard, error) {
	username = strings.TrimSpace(username)
	secret = strings.TrimSpace(secret)
	if username == "" || secret == "" {
		return nil, errors.New("user_name and user_secret are required")
	}
	return &UserGuard{
		username:     username,
		secret:       []byte(secret),
		sessionState: newState(defaultUserSessionTTL),
	}, nil
}

func (g *UserGuard) ValidateCredentials(username, secret, remoteAddr string) error {
	ip := remoteIP(remoteAddr)
	if ip == "" {
		return ErrUserUnauthorized
	}
	return g.authenticate(ip, func() bool {
		return g.validUsername(username) && g.validSecret(secret)
	}, ErrUserUnauthorized, ErrUserBlocked)
}

func (g *UserGuard) ValidSession(token, remoteAddr string) bool {
	return g.ValidateSession(token, remoteAddr)
}

func (g *UserGuard) validUsername(v string) bool {
	v = strings.TrimSpace(v)
	if len(v) != len(g.username) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(v), []byte(g.username)) == 1
}

func (g *UserGuard) validSecret(v string) bool {
	vb := []byte(strings.TrimSpace(v))
	if len(vb) == 0 || len(g.secret) == 0 {
		return false
	}
	if len(vb) != len(g.secret) {
		return false
	}
	return subtle.ConstantTimeCompare(vb, g.secret) == 1
}

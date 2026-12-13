package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

const SessionCookieName = "discover_admin_session"
const defaultAdminSessionTTL = 24 * time.Hour

type Guard struct {
	secret []byte
	cidrs  []*net.IPNet

	sessionState
}

var (
	ErrBlocked      = errors.New("too many failed auth attempts; try again later")
	ErrUnauthorized = errors.New("unauthorized")
)

func New(secret string, allowedCIDRs []string) (*Guard, error) {
	if strings.TrimSpace(secret) == "" {
		return nil, errors.New("admin_secret is required")
	}
	if allowedCIDRs == nil {
		return nil, errors.New("admin CIDRs must be an explicit array; [] allows all addresses")
	}
	g := &Guard{
		secret:       []byte(strings.TrimSpace(secret)),
		sessionState: newState(defaultAdminSessionTTL),
	}
	for i, s := range allowedCIDRs {
		_, n, err := net.ParseCIDR(strings.TrimSpace(s))
		if err != nil {
			return nil, fmt.Errorf("invalid admin CIDR at index %d", i)
		}
		g.cidrs = append(g.cidrs, n)
	}
	return g, nil
}

func (g *Guard) AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Referrer-Policy", "no-referrer")
		if !g.AllowRemote(r.RemoteAddr) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		if token, err := r.Cookie(SessionCookieName); err == nil && g.active(token.Value) {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("WWW-Authenticate", `Bearer realm="admin"`)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
}

func (g *Guard) ValidateSecret(secret, remoteAddr string) error {
	ip := remoteIP(remoteAddr)
	if ip == "" {
		return ErrUnauthorized
	}
	return g.authenticate(ip, func() bool { return g.validSecret(secret) }, ErrUnauthorized, ErrBlocked)
}

func (g *Guard) AllowRemote(remoteAddr string) bool {
	ip := remoteIP(remoteAddr)
	if ip == "" {
		return false
	}
	if len(g.cidrs) == 0 {
		return true
	}
	return g.allowIP(ip)
}

func (g *Guard) validSecret(v string) bool {
	vb := []byte(strings.TrimSpace(v))
	if len(vb) == 0 || len(g.secret) == 0 {
		return false
	}
	if len(vb) != len(g.secret) {
		return false
	}
	return subtle.ConstantTimeCompare(vb, g.secret) == 1
}

func (g *Guard) allowIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	for _, cidr := range g.cidrs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

func remoteIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return ""
	}
	return ip.String()
}

func newRandomToken(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

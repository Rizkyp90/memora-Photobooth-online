package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"memora/backend/internal/config"
)

const AdminCookieName = "memora_admin"

type AdminSession struct {
	ID      string
	Expires time.Time
}

// AdminAuth guards the admin dashboard. There is exactly one admin identity,
// configured through the environment, so no account table is needed. Sessions
// are HMAC signed cookies and can be revoked until they expire.
type AdminAuth struct {
	username string
	hash     []byte
	secret   []byte
	ttl      time.Duration

	mu      sync.Mutex
	revoked map[string]time.Time
}

func NewAdminAuth(cfg *config.Config) (*AdminAuth, error) {
	hash := []byte(cfg.AdminPasswordHash)
	if len(hash) == 0 {
		h, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), 12)
		if err != nil {
			return nil, err
		}
		hash = h
	} else if _, err := bcrypt.Cost(hash); err != nil {
		return nil, errors.New("ADMIN_PASSWORD_HASH is not a valid bcrypt hash")
	}
	return &AdminAuth{
		username: cfg.AdminUsername,
		hash:     hash,
		secret:   []byte(cfg.SessionSecret),
		ttl:      time.Duration(cfg.AdminSessionHours) * time.Hour,
		revoked:  map[string]time.Time{},
	}, nil
}

func (a *AdminAuth) TTL() time.Duration { return a.ttl }
func (a *AdminAuth) Username() string   { return a.username }

// Verify always runs the bcrypt comparison so response time does not reveal
// whether the username was correct.
func (a *AdminAuth) Verify(username, password string) bool {
	userOK := subtle.ConstantTimeCompare([]byte(username), []byte(a.username)) == 1
	pwErr := bcrypt.CompareHashAndPassword(a.hash, []byte(password))
	return userOK && pwErr == nil
}

func (a *AdminAuth) Issue() (token string, sess AdminSession, err error) {
	raw := make([]byte, 16)
	if _, err = rand.Read(raw); err != nil {
		return "", AdminSession{}, err
	}
	sess = AdminSession{ID: hex.EncodeToString(raw), Expires: time.Now().Add(a.ttl).UTC()}
	payload := sess.ID + "|" + strconv.FormatInt(sess.Expires.Unix(), 10)
	enc := base64.RawURLEncoding.EncodeToString([]byte(payload))
	return enc + "." + a.sign(enc), sess, nil
}

func (a *AdminAuth) Parse(token string) (AdminSession, bool) {
	enc, sig, ok := strings.Cut(token, ".")
	if !ok || !hmac.Equal([]byte(sig), []byte(a.sign(enc))) {
		return AdminSession{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(enc)
	if err != nil {
		return AdminSession{}, false
	}
	id, expRaw, ok := strings.Cut(string(payload), "|")
	exp, perr := strconv.ParseInt(expRaw, 10, 64)
	if !ok || perr != nil || time.Now().Unix() >= exp {
		return AdminSession{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, gone := a.revoked[id]; gone {
		return AdminSession{}, false
	}
	return AdminSession{ID: id, Expires: time.Unix(exp, 0).UTC()}, true
}

func (a *AdminAuth) Revoke(s AdminSession) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	for id, exp := range a.revoked { // drop entries that expired anyway
		if now.After(exp) {
			delete(a.revoked, id)
		}
	}
	a.revoked[s.ID] = s.Expires
}

// CSRFToken is derived from the session, so the browser must read it from the
// API response and send it in the X-CSRF-Token header on state changing calls.
func (a *AdminAuth) CSRFToken(s AdminSession) string {
	return a.sign("csrf|" + s.ID)
}

func (a *AdminAuth) CSRFValid(s AdminSession, given string) bool {
	return given != "" && hmac.Equal([]byte(given), []byte(a.CSRFToken(s)))
}

func (a *AdminAuth) sign(msg string) string {
	m := hmac.New(sha256.New, a.secret)
	m.Write([]byte(msg))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

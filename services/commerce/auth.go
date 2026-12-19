package commerce

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	store "github.com/klozon-ai/klozon/service"
	"golang.org/x/crypto/bcrypt"
)

const defaultSessionTTL = 24 * time.Hour

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrNotFound           = errors.New("not found")
)

// User represents a member account in Track B (users table).
type User struct {
	ID        string `json:"id"`
	Site      string `json:"site"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// SessionClaims holds signed member session claims, isolated from CLI api_tokens.
type SessionClaims struct {
	UserID string `json:"userId"`
	Site   string `json:"site"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
}

// AuthResult is returned by register and login operations.
type AuthResult struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

// NewRandomSecret generates a 32-byte random secret for signing member session tokens.
func NewRandomSecret() []byte {
	buf := make([]byte, 32)
	_, _ = rand.Read(buf)
	return buf
}

// HashPassword hashes a plaintext password using bcrypt.
func HashPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}
	if len(password) > 72 {
		return "", fmt.Errorf("%w: password must be at most 72 bytes", ErrInvalidInput)
	}
	digest, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(digest), nil
}

// VerifyPassword compares a plaintext password against a stored bcrypt hash.
func VerifyPassword(password, encoded string) bool {
	return bcrypt.CompareHashAndPassword([]byte(encoded), []byte(password)) == nil
}

// SignSessionToken creates an HMAC-SHA256 signed session token for a member user.
func SignSessionToken(user *User, secret []byte, ttl time.Duration) (string, error) {
	if ttl <= 0 {
		ttl = defaultSessionTTL
	}
	claims := SessionClaims{
		UserID: user.ID,
		Site:   user.Site,
		Email:  user.Email,
		Role:   user.Role,
		Exp:    time.Now().UTC().Add(ttl).Unix(),
	}
	raw, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(raw)
	sig := signPayload(payload, secret)
	return payload + "." + sig, nil
}

// VerifySessionToken verifies the signature and expiration of a member session token.
func VerifySessionToken(tokenStr string, secret []byte) (*SessionClaims, error) {
	payload, sig, ok := strings.Cut(strings.TrimSpace(tokenStr), ".")
	if !ok || payload == "" || sig == "" {
		return nil, ErrUnauthorized
	}
	expectedSig := signPayload(payload, secret)
	if subtle.ConstantTimeCompare([]byte(sig), []byte(expectedSig)) != 1 {
		return nil, ErrUnauthorized
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, ErrUnauthorized
	}
	var claims SessionClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return nil, ErrUnauthorized
	}
	if claims.UserID == "" || time.Now().UTC().Unix() > claims.Exp {
		return nil, ErrUnauthorized
	}
	return &claims, nil
}

func signPayload(payload string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// RegisterUser creates a new active member in the users table.
func RegisterUser(ctx context.Context, db store.DB, site, email, password, name string) (*User, error) {
	site = normalizeSite(site)
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("%w: valid email is required", ErrInvalidInput)
	}
	pwHash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	var existingID string
	err = db.QueryRowContext(ctx, `SELECT id FROM svc_shop_users WHERE site = ? AND email = ?`, site, email).Scan(&existingID)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("check existing user: %w", err)
	}

	id := uuid.NewString()
	now := db.Dialect().FormatTime(time.Now())
	_, err = db.ExecContext(ctx,
		`INSERT INTO svc_shop_users (id, site, email, name, password_hash, role, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, 'member', 'active', ?, ?)`,
		id, site, email, strings.TrimSpace(name), pwHash, now, now,
	)
	if err != nil {
		return nil, fmt.Errorf("insert user: %w", err)
	}

	return &User{
		ID:        id,
		Site:      site,
		Email:     email,
		Name:      strings.TrimSpace(name),
		Role:      "member",
		Status:    "active",
		CreatedAt: now,
	}, nil
}

// LoginUser authenticates a member by email and password and returns a signed session token.
func LoginUser(ctx context.Context, db store.DB, site, email, password string, secret []byte) (*AuthResult, error) {
	return LoginUserWithTTL(ctx, db, site, email, password, secret, defaultSessionTTL)
}

// LoginUserWithTTL authenticates a member by email and password using an explicit session TTL.
func LoginUserWithTTL(ctx context.Context, db store.DB, site, email, password string, secret []byte, ttl time.Duration) (*AuthResult, error) {
	site = normalizeSite(site)
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	var u User
	var pwHash string
	err := db.QueryRowContext(ctx,
		`SELECT id, site, email, name, password_hash, role, status, created_at
		 FROM svc_shop_users WHERE site = ? AND email = ?`,
		site, email,
	).Scan(&u.ID, &u.Site, &u.Email, &u.Name, &pwHash, &u.Role, &u.Status, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, fmt.Errorf("query user: %w", err)
	}
	if u.Status != "active" || !VerifyPassword(password, pwHash) {
		return nil, ErrInvalidCredentials
	}

	tok, err := SignSessionToken(&u, secret, ttl)
	if err != nil {
		return nil, fmt.Errorf("sign session token: %w", err)
	}
	return &AuthResult{Token: tok, User: &u}, nil
}

// GetUserByID fetches an active member profile by ID and site.
func GetUserByID(ctx context.Context, db store.DB, site, userID string) (*User, error) {
	site = normalizeSite(site)
	var u User
	err := db.QueryRowContext(ctx,
		`SELECT id, site, email, name, role, status, created_at
		 FROM svc_shop_users WHERE id = ? AND site = ? AND status = 'active'`,
		userID, site,
	).Scan(&u.ID, &u.Site, &u.Email, &u.Name, &u.Role, &u.Status, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("query user by id: %w", err)
	}
	return &u, nil
}

func normalizeSite(site string) string {
	s := strings.TrimSpace(site)
	if s == "" {
		return "default"
	}
	return s
}

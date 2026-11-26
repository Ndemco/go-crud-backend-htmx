package auth

import (
	"context"
	"errors"
	"time"

	"github.com/ndemco/fantasy-draft-assistant/internal/store"
)

const SessionCookieName = "session_token"

const sessionDuration = 30 * 24 * time.Hour

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrInvalidSession = errors.New("invalid or expired session")

type Service struct {
	accountStore *store.AccountStore
	sessionStore *store.SessionStore

	// secureCookies controls the Secure flag on the session cookie. It
	// should be true in production (HTTPS) and false for local HTTP dev.
	secureCookies bool
}

func NewService(accountStore *store.AccountStore, sessionStore *store.SessionStore, secureCookies bool) *Service {
	return &Service{accountStore: accountStore, sessionStore: sessionStore, secureCookies: secureCookies}
}

// SignUp creates a new account and starts a session for it, returning the
// account along with the raw session token to hand to the client (as a
// cookie) and its expiry.
func (s *Service) SignUp(ctx context.Context, email, name, password string) (account *store.Account, token string, expiresAt time.Time, err error) {
	hash, err := HashPassword(password)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	account, err = s.accountStore.Create(ctx, email, name, hash)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	token, expiresAt, err = s.createSession(ctx, account.ID)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	return account, token, expiresAt, nil
}

// Login verifies the given credentials and starts a new session, returning
// the raw token to hand to the client (as a cookie) and its expiry.
func (s *Service) Login(ctx context.Context, email, password string) (token string, expiresAt time.Time, err error) {
	account, err := s.accountStore.GetByEmail(ctx, email)
	if err != nil || account.PasswordHash == nil || !VerifyPassword(*account.PasswordHash, password) {
		return "", time.Time{}, ErrInvalidCredentials
	}

	return s.createSession(ctx, account.ID)
}

func (s *Service) createSession(ctx context.Context, accountID string) (token string, expiresAt time.Time, err error) {
	token, err = generateToken()
	if err != nil {
		return "", time.Time{}, err
	}

	expiresAt = time.Now().Add(sessionDuration)
	if _, err := s.sessionStore.Create(ctx, accountID, hashToken(token), expiresAt); err != nil {
		return "", time.Time{}, err
	}

	return token, expiresAt, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.sessionStore.DeleteByTokenHash(ctx, hashToken(token))
}

// Authenticate resolves a raw session token to the account it belongs to,
// rejecting expired sessions.
func (s *Service) Authenticate(ctx context.Context, token string) (*store.Account, error) {
	sess, err := s.sessionStore.GetByTokenHash(ctx, hashToken(token))
	if err != nil {
		return nil, ErrInvalidSession
	}
	if sess.ExpiresAt.Before(time.Now()) {
		return nil, ErrInvalidSession
	}
	return s.accountStore.GetByID(ctx, sess.AccountID)
}

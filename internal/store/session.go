package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSessionNotFound = errors.New("session not found")

type Session struct {
	ID        string
	AccountID string
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type SessionStore struct {
	pool *pgxpool.Pool
}

func NewSessionStore(pool *pgxpool.Pool) *SessionStore {
	return &SessionStore{pool: pool}
}

func (s *SessionStore) Create(ctx context.Context, accountID, tokenHash string, expiresAt time.Time) (*Session, error) {
	row := s.pool.QueryRow(ctx,
		`INSERT INTO session (account_id, token_hash, expires_at)
		 VALUES ($1, $2, $3)
		 RETURNING id, account_id, token_hash, expires_at, created_at`,
		accountID, tokenHash, expiresAt,
	)

	var sess Session
	if err := row.Scan(&sess.ID, &sess.AccountID, &sess.TokenHash, &sess.ExpiresAt, &sess.CreatedAt); err != nil {
		return nil, err
	}
	return &sess, nil
}

func (s *SessionStore) GetByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT id, account_id, token_hash, expires_at, created_at
		 FROM session WHERE token_hash = $1`,
		tokenHash,
	)

	var sess Session
	if err := row.Scan(&sess.ID, &sess.AccountID, &sess.TokenHash, &sess.ExpiresAt, &sess.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}
	return &sess, nil
}

func (s *SessionStore) DeleteByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM session WHERE token_hash = $1`, tokenHash)
	return err
}

package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"video_upload/internal/dataaccess/database"
)

const sessionIDByteCount = 32

var ErrInvalidSession = errors.New("invalid or expired session")

type Session interface {
	Create(ctx context.Context, accountID uint64) (string, error)
	GetAccountID(ctx context.Context, sessionID string) (uint64, error)
	Delete(ctx context.Context, sessionID string) error
	DeleteAllOfAccount(ctx context.Context, accountID uint64) error
	WithDatabase(database database.Database) Session
}

type session struct {
	sessionDataAccessor database.SessionDataAccessor
	expiresIn           time.Duration
}

func NewSession(sessionDataAccessor database.SessionDataAccessor, expiresIn time.Duration) Session {
	return &session{
		sessionDataAccessor: sessionDataAccessor,
		expiresIn:           expiresIn,
	}
}

func hashSessionID(sessionID string) string {
	sum := sha256.Sum256([]byte(sessionID))
	return hex.EncodeToString(sum[:])
}

func (s *session) Create(ctx context.Context, accountID uint64) (string, error) {
	// 1. Tạo 32 byte ngẫu nhiên rồi đổi thành chuỗi
	idBytes := make([]byte, sessionIDByteCount)
	if _, err := rand.Read(idBytes); err != nil {
		return "", fmt.Errorf("failed to generate session id: %w", err)
	}
	sessionID := base64.RawURLEncoding.EncodeToString(idBytes)

	//Dọn session cũ đã hết hạn của tài khoản này
	now := time.Now()
	if err := s.sessionDataAccessor.DeleteExpiredSessionsOfAccount(ctx, accountID, now); err != nil {
		return "", err
	}

	
	err := s.sessionDataAccessor.CreateSession(ctx, database.Session{
		IDHash:      hashSessionID(sessionID),
		OfAccountID: accountID,
		ExpiresAt:   now.Add(s.expiresIn),
	})
	if err != nil {
		return "", err
	}

	return sessionID, nil
}

func (s *session) GetAccountID(ctx context.Context, sessionID string) (uint64, error) {
	existingSession, err := s.sessionDataAccessor.GetSession(ctx, hashSessionID(sessionID))
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrInvalidSession
	}
	if err != nil {
		return 0, err
	}

	if !time.Now().Before(existingSession.ExpiresAt) {
		return 0, ErrInvalidSession
	}

	return existingSession.OfAccountID, nil
}

func (s *session) Delete(ctx context.Context, sessionID string) error {
	return s.sessionDataAccessor.DeleteSession(ctx, hashSessionID(sessionID))
}

func (s *session) DeleteAllOfAccount(ctx context.Context, accountID uint64) error {
	return s.sessionDataAccessor.DeleteSessionsOfAccount(ctx, accountID)
}

func (s *session) WithDatabase(database database.Database) Session {
	return &session{
		sessionDataAccessor: s.sessionDataAccessor.WithDatabase(database),
		expiresIn:           s.expiresIn,
	}
}
package database

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/doug-martin/goqu/v9"
)

var TabNameSessions = goqu.T("sessions")

const (
	ColNameSessionsIDHash      = "id_hash"
	ColNameSessionsOfAccountID = "of_account_id"
	ColNameSessionsExpiresAt   = "expires_at"
)

type Session struct {
	IDHash      string    `db:"id_hash"`
	OfAccountID uint64    `db:"of_account_id"`
	ExpiresAt   time.Time `db:"expires_at"`
}

type SessionDataAccessor interface {
	CreateSession(ctx context.Context, session Session) error
	GetSession(ctx context.Context, idHash string) (Session, error)
	DeleteSession(ctx context.Context, idHash string) error
	DeleteSessionsOfAccount(ctx context.Context, accountID uint64) error
	DeleteExpiredSessionsOfAccount(ctx context.Context, accountID uint64, now time.Time) error
	WithDatabase(database Database) SessionDataAccessor
}

type sessionDataAccessor struct {
	database Database
}

func NewSessionDataAccessor(database *goqu.Database) SessionDataAccessor {
	return &sessionDataAccessor{database: database}
}

func (s *sessionDataAccessor) CreateSession(ctx context.Context, session Session) error {
	_, err := s.database.
		Insert(TabNameSessions).
		Rows(goqu.Record{
			ColNameSessionsIDHash:      session.IDHash,
			ColNameSessionsOfAccountID: session.OfAccountID,
			ColNameSessionsExpiresAt:   session.ExpiresAt,
		}).
		Executor().
		ExecContext(ctx)
	if err != nil {
		log.Printf("failed to create session %v", err)
		return err
	}
	return nil
}

func (s *sessionDataAccessor) GetSession(ctx context.Context, idHash string) (Session, error) {
	session := Session{}
	found, err := s.database.
		From(TabNameSessions).
		Where(goqu.C(ColNameSessionsIDHash).Eq(idHash)).
		ScanStructContext(ctx, &session)
	if err != nil {
		log.Printf("failed to get session %v", err)
		return Session{}, err
	}
	if !found {
		return Session{}, sql.ErrNoRows
	}
	return session, nil
}

// Đăng xuất một thiết bị
func (s *sessionDataAccessor) DeleteSession(ctx context.Context, idHash string) error {
	return s.deleteWhere(ctx, goqu.C(ColNameSessionsIDHash).Eq(idHash))
}

// Đăng xuất mọi thiết bị, dùng khi đổi mật khẩu
func (s *sessionDataAccessor) DeleteSessionsOfAccount(ctx context.Context, accountID uint64) error {
	return s.deleteWhere(ctx, goqu.C(ColNameSessionsOfAccountID).Eq(accountID))
}

// Dọn các session đã hết hạn
func (s *sessionDataAccessor) DeleteExpiredSessionsOfAccount(ctx context.Context, accountID uint64, now time.Time) error {
	return s.deleteWhere(
		ctx,
		goqu.C(ColNameSessionsOfAccountID).Eq(accountID),
		goqu.C(ColNameSessionsExpiresAt).Lte(now),
	)
}

func (s *sessionDataAccessor) deleteWhere(ctx context.Context, conditions ...goqu.Expression) error {
	_, err := s.database.
		Delete(TabNameSessions).
		Where(conditions...).
		Executor().
		ExecContext(ctx)
	if err != nil {
		log.Printf("failed to delete sessions %v", err)
		return err
	}
	return nil
}

func (s *sessionDataAccessor) WithDatabase(database Database) SessionDataAccessor {
	return &sessionDataAccessor{database: database}
}
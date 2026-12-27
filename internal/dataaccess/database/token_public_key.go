package database

import (
	"context"
	"database/sql"
	"github.com/doug-martin/goqu/v9"
	"log"
)

var (
	TabNameTokenPublicKey = goqu.T("token_public")
)

const (
	ColNameTokenPublicKeysID        = "id"
	ColNameTokenPublicKeysPublicKey = "token_public_key"
)

type TokenPublicKey struct {
	TokenID        uint64 `db:"id"`
	TokenPublicKey string `db:"token_public_key"`
}

type TokenPublicKeyDataAccessor interface {
	CreatePublicKey(ctx context.Context, tokenPublicKey TokenPublicKey) (uint64, error)
	GetPublicKey(ctx context.Context, id uint64) (TokenPublicKey, error)
	WithDatabase(database Database) TokenPublicKeyDataAccessor
}

type tokenPublicKeyDataAccessor struct {
	database Database
}

func NewTokenPublicKeyDataAccessor(
	database *goqu.Database,
) TokenPublicKeyDataAccessor {
	return &tokenPublicKeyDataAccessor{
		database: database,
	}
}

func (t *tokenPublicKeyDataAccessor) CreatePublicKey(ctx context.Context, tokenPublicKey TokenPublicKey) (uint64, error) {
	result, err := t.database.
		Insert(TabNameTokenPublicKey).
		Rows(goqu.Record{
			ColNameTokenPublicKeysPublicKey: tokenPublicKey.TokenPublicKey,
		}).
		Executor().
		ExecContext(ctx)
	if err != nil {
		log.Printf("failed to create public key %v", err)
		return 0, err
	}
	tokenID, err := result.LastInsertId()
	if err != nil {
		log.Printf("failed to get last inserted id %v", err)
		return 0, err
	}
	return uint64(tokenID), nil
}
func (t *tokenPublicKeyDataAccessor) GetPublicKey(ctx context.Context, id uint64) (TokenPublicKey, error) {
	tokenPublicKey := TokenPublicKey{}
	found, err := t.database.
		From(TabNameTokenPublicKey).
		Where(
			goqu.C(ColNameTokenPublicKeysID).Eq(id),
		).
		ScanStructContext(ctx, &tokenPublicKey)
	if err != nil {
		log.Printf("failed to get public key %v", err)
		return TokenPublicKey{}, err
	}

	if !found {
		return TokenPublicKey{}, sql.ErrNoRows
	}
	return tokenPublicKey, nil
}
func (t *tokenPublicKeyDataAccessor) WithDatabase(database Database) TokenPublicKeyDataAccessor {
	return &tokenPublicKeyDataAccessor{
		database: database,
	}
}

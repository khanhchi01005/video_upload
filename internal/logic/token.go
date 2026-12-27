package logic

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"video_upload/internal/dataaccess/database"
)

const (
	rs512KeyPairBitCount = 2048
)

var (
	errTokenPublicKeyNotFound  = errors.New("token public key not found")
	errUnexpectedSigningMethod = errors.New("unexpected signing method")
	errCannotGetTokensClaims   = errors.New("cannot get token's claims")
	errCannotGetTokensKidClaim = errors.New("cannot get token's kid claim")
	errCannotGetTokensSubClaim = errors.New("cannot get token's sub claim")
	errCannotGetTokensExpClaim = errors.New("cannot get token's exp claim")
	ErrInvalidToken           = errors.New("invalid token")
	errFailedToSignToken       = errors.New("failed to sign token")
)

type Token interface {
	GetToken(ctx context.Context, accountID uint64) (string, time.Time, error)
	GetAccountIDAndExpireTime(ctx context.Context, token string) (uint64, time.Time, error)
	WithDatabase(database database.Database) Token
}

type token struct {
	accountDataAccessor        database.AccountDataAccessor
	tokenPublicKeyDataAccessor database.TokenPublicKeyDataAccessor
	expiresIn                  time.Duration
	privateKey                 *rsa.PrivateKey
	tokenPublicKeyID           uint64
}

func pemEncodePublicKey(pubKey *rsa.PublicKey) ([]byte, error) {
	pubBytes, err := x509.MarshalPKIXPublicKey(pubKey)
	if err != nil {
		return nil, err
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	}), nil
}

// NewToken generates a new RSA key pair and stores its public key in the database.
func NewToken(
	accountDataAccessor database.AccountDataAccessor,
	tokenPublicKeyDataAccessor database.TokenPublicKeyDataAccessor,
	expiresIn time.Duration,
) (Token, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, rs512KeyPairBitCount)
	if err != nil {
		return nil, fmt.Errorf("failed to generate rsa key pair: %w", err)
	}

	publicKeyBytes, err := pemEncodePublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to encode public key in pem format: %w", err)
	}

	tokenPublicKeyID, err := tokenPublicKeyDataAccessor.CreatePublicKey(
		context.Background(),
		database.TokenPublicKey{TokenPublicKey: string(publicKeyBytes)},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create public key entry in database: %w", err)
	}

	return &token{
		accountDataAccessor:        accountDataAccessor,
		tokenPublicKeyDataAccessor: tokenPublicKeyDataAccessor,
		expiresIn:                  expiresIn,
		privateKey:                 privateKey,
		tokenPublicKeyID:           tokenPublicKeyID,
	}, nil
}

func (t *token) getJWTPublicKey(ctx context.Context, id uint64) (*rsa.PublicKey, error) {
	tokenPublicKey, err := t.tokenPublicKeyDataAccessor.GetPublicKey(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errTokenPublicKeyNotFound
		}

		return nil, err
	}

	return jwt.ParseRSAPublicKeyFromPEM([]byte(tokenPublicKey.TokenPublicKey))
}

func (t *token) GetAccountIDAndExpireTime(ctx context.Context, tokenString string) (uint64, time.Time, error) {
	parsedToken, err := jwt.Parse(tokenString, func(parsedToken *jwt.Token) (interface{}, error) {
		if _, ok := parsedToken.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errUnexpectedSigningMethod
		}

		claims, ok := parsedToken.Claims.(jwt.MapClaims)
		if !ok {
			return nil, errCannotGetTokensClaims
		}

		tokenPublicKeyID, ok := claims["kid"].(float64)
		if !ok {
			return nil, errCannotGetTokensKidClaim
		}

		return t.getJWTPublicKey(ctx, uint64(tokenPublicKeyID))
	})
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return 0, time.Time{}, errCannotGetTokensClaims
	}

	accountID, ok := claims["sub"].(float64)
	if !ok {
		return 0, time.Time{}, errCannotGetTokensSubClaim
	}

	expireTimeUnix, ok := claims["exp"].(float64)
	if !ok {
		return 0, time.Time{}, errCannotGetTokensExpClaim
	}

	return uint64(accountID), time.Unix(int64(expireTimeUnix), 0), nil
}

func (t *token) GetToken(ctx context.Context, accountID uint64) (string, time.Time, error) {
	expireTime := time.Now().Add(t.expiresIn)
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodRS512, jwt.MapClaims{
		"sub": accountID,
		"exp": expireTime.Unix(),
		"kid": t.tokenPublicKeyID,
	})

	tokenString, err := jwtToken.SignedString(t.privateKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("%w: %w", errFailedToSignToken, err)
	}

	return tokenString, expireTime, nil
}

func (t *token) WithDatabase(database database.Database) Token {
	return &token{
		accountDataAccessor:        t.accountDataAccessor.WithDatabase(database),
		tokenPublicKeyDataAccessor: t.tokenPublicKeyDataAccessor.WithDatabase(database),
		expiresIn:                  t.expiresIn,
		privateKey:                 t.privateKey,
		tokenPublicKeyID:           t.tokenPublicKeyID,
	}
}

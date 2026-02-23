package repository

import (
	"context"
	"errors"
	"time"

	"github.com/FlynntDev/Parrot-Help-Desk/internal/db"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshToken struct {
	ID        int
	UserID    int
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		userID int,
		tokenHash string,
		expiresAt time.Time,
	) error

	GetByHash(
		ctx context.Context,
		tokenHash string,
	) (*RefreshToken, error)

	Revoke(
		ctx context.Context,
		tokenHash string,
	) error

	RevokeAllByUser(
		ctx context.Context,
		userID int,
	) error

	Rotate(
		ctx context.Context,
		userID int,
		oldTokenHash string,
		newTokenHash string,
		expiresAt time.Time,
	) error
}

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

type RefreshTokenPG struct {
	pool *pgxpool.Pool
}

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenPG {
	return &RefreshTokenPG{pool: pool}
}

func (r *RefreshTokenPG) Create(
	ctx context.Context,
	userID int,
	tokenHash string,
	expiresAt time.Time,
) error {
	const q = `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`

	_, err := r.pool.Exec(ctx, q, userID, tokenHash, expiresAt)
	return err
}

func (r *RefreshTokenPG) GetByHash(
	ctx context.Context,
	tokenHash string,
) (*RefreshToken, error) {
	const q = `
		SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1
	`

	var rt RefreshToken

	err := r.pool.QueryRow(ctx, q, tokenHash).
		Scan(
			&rt.ID,
			&rt.UserID,
			&rt.TokenHash,
			&rt.ExpiresAt,
			&rt.RevokedAt,
			&rt.CreatedAt,
		)
	if err != nil {
		return nil, ErrRefreshTokenNotFound
	}

	return &rt, nil
}

func (r *RefreshTokenPG) Revoke(
	ctx context.Context,
	tokenHash string,
) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`

	_, err := r.pool.Exec(ctx, q, tokenHash)
	return err
}

func (r *RefreshTokenPG) RevokeAllByUser(
	ctx context.Context,
	userID int,
) error {
	const q = `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL
	`

	_, err := r.pool.Exec(ctx, q, userID)
	return err
}

func (r *RefreshTokenPG) Rotate(
	ctx context.Context,
	userID int,
	oldTokenHash string,
	newTokenHash string,
	expiresAt time.Time,
) error {
	return db.WithTx(ctx, r.pool, func(tx pgx.Tx) error {
		const revokeQ = `
			UPDATE refresh_tokens
			SET revoked_at = NOW()
			WHERE token_hash = $1
			  AND user_id = $2
			  AND revoked_at IS NULL
			  AND expires_at > NOW()
		`

		revokeResult, err := tx.Exec(ctx, revokeQ, oldTokenHash, userID)
		if err != nil {
			return err
		}
		if revokeResult.RowsAffected() == 0 {
			return ErrRefreshTokenNotFound
		}

		const insertQ = `
			INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
			VALUES ($1, $2, $3)
		`

		if _, err := tx.Exec(ctx, insertQ, userID, newTokenHash, expiresAt); err != nil {
			return err
		}

		return nil
	})
}

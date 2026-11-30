package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"giandev/ms/domain/value_object"
)

type FindUserByEmailWithPostgresImpl struct {
	DB *sql.DB
}

func (r *FindUserByEmailWithPostgresImpl) ExecuteImpl(ctx context.Context, email string) (entities.User, error) {
	const query = `
		SELECT u.id, u.email, u.full_name, u.password_hash, rl.name, u.is_active, u.created_at, u.updated_at
		FROM users u
		INNER JOIN roles rl ON rl.id = u.role_id
		WHERE LOWER(u.email) = LOWER($1);
	`

	var user entities.User
	var roleName string
	err := r.DB.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&user.PasswordHash,
		&roleName,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entities.User{}, domain_errors.ErrNotFound
		}
		return entities.User{}, fmt.Errorf("find user by email: %w", err)
	}

	user.Role = value_object.Role(roleName)
	user.CreatedAt = user.CreatedAt.UTC()
	user.UpdatedAt = user.UpdatedAt.UTC()
	return user, nil
}

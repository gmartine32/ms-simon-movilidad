package auth

import (
	"context"
	"database/sql"
	"fmt"
	"giandev/ms/domain/entities"
	domain_errors "giandev/ms/domain/errors"
	"strings"
)

type CreateUserWithPostgresImpl struct {
	DB *sql.DB
}

func (r *CreateUserWithPostgresImpl) ExecuteImpl(ctx context.Context, user entities.User) (entities.User, error) {
	const query = `
		INSERT INTO users (email, full_name, password_hash, role_id, is_active)
		SELECT LOWER($1), $2, $3, rl.id, $4
		FROM roles rl
		WHERE rl.name = $5
		RETURNING id, email, full_name, password_hash, is_active, created_at, updated_at;
	`

	var created entities.User
	err := r.DB.QueryRowContext(ctx, query,
		user.Email,
		user.FullName,
		user.PasswordHash,
		user.IsActive,
		string(user.Role),
	).Scan(
		&created.ID,
		&created.Email,
		&created.FullName,
		&created.PasswordHash,
		&created.IsActive,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "23505") {
			return entities.User{}, domain_errors.ErrAlreadyExists
		}
		return entities.User{}, fmt.Errorf("create user: %w", err)
	}

	created.Role = user.Role
	created.CreatedAt = created.CreatedAt.UTC()
	created.UpdatedAt = created.UpdatedAt.UTC()
	return created, nil
}

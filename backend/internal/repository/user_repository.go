package repository

import (
	"context"

	"community-nexus/internal/model"
	"community-nexus/pkg/database"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	FindByUsername(ctx context.Context, username string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error)
	AddUserRole(ctx context.Context, userID, roleID uuid.UUID) error
	FindRoleByName(ctx context.Context, name string) (*model.Role, error)
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	query := `
		INSERT INTO users (id, username, password, name, phone, email, avatar, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING created_at, updated_at
	`

	return database.DB.QueryRow(ctx, query,
		user.ID, user.Username, user.Password, user.Name,
		user.Phone, user.Email, user.Avatar, user.Status,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	query := `
		SELECT id, username, password, name, phone, email, avatar, status, created_at, updated_at
		FROM users WHERE id = $1
	`

	var user model.User
	err := database.DB.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Username, &user.Password, &user.Name,
		&user.Phone, &user.Email, &user.Avatar, &user.Status,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `
		SELECT id, username, password, name, phone, email, avatar, status, created_at, updated_at
		FROM users WHERE username = $1
	`

	var user model.User
	err := database.DB.QueryRow(ctx, query, username).Scan(
		&user.ID, &user.Username, &user.Password, &user.Name,
		&user.Phone, &user.Email, &user.Avatar, &user.Status,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	query := `
		UPDATE users 
		SET username = $2, password = $3, name = $4, phone = $5, email = $6, 
		    avatar = $7, status = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`

	_, err := database.DB.Exec(ctx, query,
		user.ID, user.Username, user.Password, user.Name,
		user.Phone, user.Email, user.Avatar, user.Status,
	)

	return err
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := database.DB.Exec(ctx, query, id)
	return err
}

func (r *userRepository) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	query := `
		SELECT r.name 
		FROM roles r
		JOIN user_roles ur ON r.id = ur.role_id
		WHERE ur.user_id = $1
	`

	rows, err := database.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}

	return roles, nil
}

func (r *userRepository) AddUserRole(ctx context.Context, userID, roleID uuid.UUID) error {
	query := `
		INSERT INTO user_roles (user_id, role_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, role_id) DO NOTHING
	`

	_, err := database.DB.Exec(ctx, query, userID, roleID)
	return err
}

func (r *userRepository) FindRoleByName(ctx context.Context, name string) (*model.Role, error) {
	query := `
		SELECT id, name, description, created_at, updated_at
		FROM roles WHERE name = $1
	`

	var role model.Role
	err := database.DB.QueryRow(ctx, query, name).Scan(
		&role.ID, &role.Name, &role.Description,
		&role.CreatedAt, &role.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &role, nil
}

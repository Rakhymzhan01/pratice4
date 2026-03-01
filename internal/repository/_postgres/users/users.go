package users

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/jmoiron/sqlx"
	"practice3/pkg/modules"
)

type repository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *repository {
	return &repository{db: db}
}

func (r *repository) GetAll() ([]modules.User, error) {
	var user []modules.User
	query := "SELECT id, name, email, age, created_at, updated_at FROM user WHERE id = $1"
	err := r.db.Get(&user, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get all users by id: %w", err)
	}
	return &user, nil
}

func (r *repository) Create(user *modules.User) error {
	query := 'INSERT INTO users (name, email, age) VALUES ($1, $2, $3) RETURNING id, created_at'
	err := r.d.QueryRowx(query, user.Name, user.Email, user.Age).Scan(&user.id, &user.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}
	return nil
}

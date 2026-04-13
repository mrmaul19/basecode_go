// internal/repository/user_repository.go
package repository

import (
	"database/sql"
	"go-fiber-crud/internal/domain"
)

type UserRepository interface {
	Create(user *domain.User) error
	FindByEmail(email string) (*domain.User, error)
	FindByID(id int) (*domain.User, error) // ✅ tambahkan ini
}

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepo{db}
}

func (r *userRepo) Create(user *domain.User) error {
	query := `INSERT INTO users (name, email, password) VALUES ($1,$2,$3)`
	return r.db.QueryRow(query, user.Name, user.Email, user.Password).Err()
}

func (r *userRepo) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	query := `SELECT id, name, email, password FROM users WHERE email=$1`
	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	return &user, err
}

func (r *userRepo) FindByID(id int) (*domain.User, error) {
	var user domain.User
	query := `SELECT id, name, email FROM users WHERE id=$1`
	err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email)
	return &user, err
}

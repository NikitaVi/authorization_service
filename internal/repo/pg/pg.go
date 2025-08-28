package pg

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/NikitaVi/authorization-service/internal/domain/models"
	"github.com/NikitaVi/authorization-service/internal/repo"
	"github.com/lib/pq"
)

type Repo struct {
	db *sql.DB
}

func NewRepo(dsn string) (*Repo, error) {
	const op = "repo.NewRepo"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Repo{db: db}, nil
}

func (r *Repo) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	const op = "repo.SaveUser"

	var id int64

	err := r.db.
		QueryRow("INSERT INTO users(email, pass_hash) VALUES ($1, $2) RETURNING id", email, passHash).
		Scan(&id)

	if err != nil {
		fmt.Println("%s", err.Error())
		var pgErr *pq.Error
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, fmt.Errorf("%s: %w", op, repo.ErrUserExists)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (r *Repo) User(ctx context.Context, email string) (models.User, error) {
	const op = "repo.User"

	var user models.User

	err := r.db.
		QueryRow("SELECT id, email, pass_hash FROM users WHERE email = $1", email).
		Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s: %w", op, repo.ErrUserNotFound)
		}
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil
}

func (r *Repo) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	const op = "repo.IsAdmin"

	var isAdmin bool
	err := r.db.QueryRow("SELECT is_admin FROM users WHERE id = $1", userId).Scan(&isAdmin)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, fmt.Errorf("%s: %w", op, repo.ErrAppNotFound)
		}

		return false, fmt.Errorf("%s: %w", op, err)
	}

	return isAdmin, nil
}

func (r *Repo) App(ctx context.Context, appId int) (models.App, error) {
	const op = "repo.App"

	var app models.App

	err := r.db.
		QueryRow("SELECT id, name, secret FROM apps WHERE id = $1", appId).
		Scan(&app.ID, &app.Name, &app.Secret)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.App{}, fmt.Errorf("%s: %w", op, repo.ErrAppNotFound)
		}
		return models.App{}, fmt.Errorf("%s: %w", op, err)
	}

	return app, nil
}

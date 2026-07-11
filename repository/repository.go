package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	db *pgxpool.Pool
}

type Users struct {
	Id        string
	FirstName string
	LastName  string
	Biography string
}

type CreateUserParams struct {
	FirstName string
	LastName  string
	Biography string
}

type UpdateUserByIdParams struct {
	Id        int64
	FirstName string
	LastName  string
	Biography string
}

type ListUsersResponse struct {
	Data []Users
}

type GetUserByIdResponse struct {
	Data Users
}

type Repository interface {
	CreateUser(ctx context.Context, user CreateUserParams)
	ListUsers(ctx context.Context) (ListUsersResponse, error)
	GetUserById(ctx context.Context, id int64) (GetUserByIdResponse, error)
	UpdateUserById(ctx context.Context, user UpdateUserByIdParams) error
	DeleteUserById(ctx context.Context, id int64) error
}

func NewStore(db *pgxpool.Pool) (r repository) {
	r = repository{db}
	return
}

func (r repository) CreateUser(ctx context.Context, user CreateUserParams) {
	_, err := r.db.Exec(ctx,
		`INSERT INTO users (first_name, last_name, biography) VALUES ($1, $2, $3) RETURNING id`,
		user.FirstName, user.LastName, user.Biography,
	)

	if err != nil {
		panic(err)
	}

}

func (r repository) ListUsers(ctx context.Context) (u ListUsersResponse, err error) {
	var users []Users
	rows, err := r.db.Query(ctx,
		`SELECT * FROM USERS`,
	)

	if err != nil {
		return ListUsersResponse{}, err
	}

	for rows.Next() {
		var u Users
		rows.Scan(&u.Id, &u.FirstName, &u.LastName, &u.Biography)
		users = append(users, u)
	}

	return ListUsersResponse{Data: users}, nil
}

func (r repository) GetUserById(ctx context.Context, id int64) (u GetUserByIdResponse, err error) {
	var user Users
	err = r.db.QueryRow(ctx, `SELECT id, first_name, last_name, biography FROM users WHERE id = $1`, id).
		Scan(&user.Id, &user.FirstName, &user.LastName, &user.Biography)

	if err != nil {
		return GetUserByIdResponse{}, err
	}

	return GetUserByIdResponse{Data: user}, nil
}

func (r repository) UpdateUserById(
	ctx context.Context,
	user UpdateUserByIdParams,
) (err error) {
	_, err = r.db.Exec(
		ctx,
		`UPDATE users SET first_name = $1, last_name = $2, biography = $3 WHERE id = $4`,
		user.FirstName, user.LastName, user.Biography, user.Id,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r repository) DeleteUserById(ctx context.Context, id int64) (err error) {
	_, err = r.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)

	if err != nil {
		return err
	}

	return nil
}

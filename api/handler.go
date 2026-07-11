package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"user-crud/repository"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
)

type User struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type CreateUserDTO struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Biography string `json:"biography"`
}

type GetUserByIdDTO struct {
	ID string `json:"id"`
}

type UpdateUserByIdDTO struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Biography *string `json:"biography"`
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func SendJSON(w http.ResponseWriter, resp Response, status int) {
	w.Header().Set("Content-Type", "application/json")
	data, err := json.Marshal(resp)

	if err != nil {
		slog.Error("Erro ao fazer Marshall de JSON", "error", err)
		SendJSON(w, Response{Error: "Something went wrong"}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)

	if _, err := w.Write(data); err != nil {
		slog.Error("Erro ao escrever o JSON", "error", err)
	}
}

func NewHandler(db repository.Repository) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Post("/users", handleCreateUser(db))
	r.Get("/users/list", handleListUsers(db))
	r.Get("/users/{id}", handleGetUserById(db))
	r.Put("/users/{id}", updateUserById(db))
	r.Delete("/users/{id}", deleteUserById(db))

	return r
}

func handleCreateUser(db repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body CreateUserDTO

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalidBody"}, http.StatusUnprocessableEntity)
			return
		}

		db.CreateUser(context.Background(), repository.CreateUserParams{
			FirstName: body.FirstName,
			LastName:  body.LastName,
			Biography: body.Biography,
		})
	}
}

func handleGetUserById(db repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		fmt.Println(id)
		data, err := db.GetUserById(context.Background(), 1)

		if errors.Is(err, pgx.ErrNoRows) {
			SendJSON(w, Response{}, http.StatusNotFound)
		}

		if err != nil {
			SendJSON(w, Response{Error: "User not found"}, http.StatusNotFound)
			return
		}

		SendJSON(w, Response{Data: data}, http.StatusOK)
	}
}

func handleListUsers(db repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := db.ListUsers(context.Background())
		if err != nil {
			SendJSON(
				w,
				Response{
					Error: "Unexpected error on listing users",
				},
				http.StatusInternalServerError,
			)
		}
		SendJSON(w, Response{Data: data}, http.StatusOK)
	}
}

func updateUserById(db repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		idInt, err := strconv.ParseInt(id, 10, 64)
		var body UpdateUserByIdDTO

		if err != nil {
			SendJSON(w, Response{Error: "Invalid value"}, http.StatusBadRequest)
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
		}

		err = db.UpdateUserById(context.Background(), repository.UpdateUserByIdParams{
			Id:        idInt,
			FirstName: *body.FirstName,
			LastName:  *body.LastName,
			Biography: *body.Biography,
		})

		if errors.Is(err, pgx.ErrNoRows) {
			SendJSON(w, Response{Error: "User not exists"}, http.StatusBadRequest)
		}

		SendJSON(w, Response{Data: ""}, http.StatusOK)

	}
}

func deleteUserById(db repository.Repository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		idInt, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			SendJSON(w, Response{Error: "Invalid value"}, http.StatusBadRequest)
		}
		err = db.DeleteUserById(context.Background(), idInt)
		if err != nil {
			SendJSON(w, Response{Error: "User not found"}, http.StatusNotFound)
		}
		SendJSON(w, Response{Data: "User deleted"}, http.StatusOK)
	}
}

// 941fb996-14be-41c9-93e5-67f65ee0b620

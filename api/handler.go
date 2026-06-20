package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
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
	Data  any 	 `json:"data,omitempty"`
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
		slog.Error("Erro ao escrever o JSON","error", err)
	}
}

func NewHandler(db map[string]User) http.Handler {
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

func handleCreateUser(db map[string]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request){
		var body CreateUserDTO

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalidBody"}, http.StatusUnprocessableEntity)
			return 
		}

		id := uuid.New()

		db[id.String()] = User{
			FirstName: body.FirstName,
			LastName: body.LastName,
			Biography: body.Biography,
		}
	}
}

func handleGetUserById(db map[string] User) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request){
		id := chi.URLParam(r, "id")
		fmt.Println(id)
		data, ok := db[id]

		if !ok {
			SendJSON(w, Response{Error: "User not found"}, http.StatusNotFound)
			return 
		}

		SendJSON(w, Response{Data: data}, http.StatusOK)
	}
}

func handleListUsers(db map[string]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		SendJSON(w, Response{Data: db}, http.StatusOK)
	}
}

func updateUserById(db map[string]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r* http.Request) {
		id := chi.URLParam(r, "id")

		var body UpdateUserByIdDTO

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			SendJSON(w, Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
		}

		user, ok := db[id]

		if !ok {
			SendJSON(w, Response{Error: "User not exists"}, http.StatusBadRequest)
		}

		if body.FirstName != nil {
            user.FirstName = *body.FirstName
        }

        if body.LastName != nil {
            user.LastName = *body.LastName
        }

        if body.Biography != nil {
            user.Biography = *body.Biography
        }

        db[id] = user

		SendJSON(w, Response{Data: user}, http.StatusOK)

	}
}

func deleteUserById(db map[string]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r* http.Request) {
		id := chi.URLParam(r, "id")
		delete(db, id)
		SendJSON(w, Response{Data: "User deleted"}, http.StatusOK)
	}
}

// 941fb996-14be-41c9-93e5-67f65ee0b620
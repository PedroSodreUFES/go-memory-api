package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func sendJSON(w http.ResponseWriter, resp Response, status int) {
	data, err := json.Marshal(resp)
	if err != nil {
		slog.Error("Erro ao fazer marshal de json.", "error", err)
		sendJSON(w, Response{Error: "Something went wrong."}, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.Error("Erro ao enviar a resposta.", "error", err)
		return
	}
}

type User struct {
	Username string
	ID       int64 `json:"id,string"` // diz pro go transformar esse campo em string para json e apelidá-lo de "id" ao invés de "ID"
	Role     string
	Password string `json:"-"` // n considera esse campo para a bilioteca json nao expor senhas
}

func main() {
	// LOGS
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(l)
	slog.Info("Serviço sendo iniciado...", "version", "1.0.0")
	l.With("app_info", slog.String("version", "1.0.0"))
	l.LogAttrs(
		context.Background(),
		slog.LevelInfo,
		"Tivemos um http request",
		slog.Group("http_data",
			slog.String("METHOD", http.MethodDelete),
			slog.Int("status", http.StatusOK),
		),
		slog.Duration("time_taken", time.Second),
		slog.String("user", "pedro_sodrem"),
	)
	
	r := chi.NewMux()

	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	// banco de dados in memory
	db := map[int64]User{
		1: {
			Username: "admin",
			ID:       1,
			Password: "admin",
			Role:     "admin",
		},
	}

	// ROTA GET
	r.Get("/horario", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		fmt.Fprintln(w, now)
	})

	// AGRUPAR ROTAS EM /api
	r.Route("/api", func(r chi.Router) {
		r.Get("/user", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintln(w, "Usuário 1")
		})
	})

	// AGrupar rotas com middleware em application/json
	r.Group(func(r chi.Router) {
		r.Use(jsonMiddleware)
		r.Get("/user/{id:[0-9]+}", handleGetUser(db)) // Pegar pathparam COM REGEX
		r.Post("/user", handlePostUser(db))
	})

	if err := http.ListenAndServe(":8080", r); err != nil {
		panic(err)
	}
}

func jsonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}

func handleGetUser(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		id, _ := strconv.ParseInt(idStr, 10, 64)

		user, ok := db[id]
		if !ok {
			sendJSON(w, Response{Error: "User not found."}, http.StatusNotFound)
			return
		}

		sendJSON(w, Response{Data: user}, http.StatusOK)
	}
}

func handlePostUser(db map[int64]User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 10000)
		data, err := io.ReadAll(r.Body)
		// validação de erros
		if err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) {
				sendJSON(w, Response{Error: "Body too large."}, http.StatusRequestEntityTooLarge)
				return
			}

			slog.Error("Falha ao ler o JSON do usuário.", "error", err)
			sendJSON(w, Response{Error: "Something went wrong."}, http.StatusInternalServerError)
			return
		}

		var user User
		if err := json.Unmarshal(data, &user); err != nil {
			sendJSON(w, Response{Error: "Invalid body."}, http.StatusUnprocessableEntity)
			return
		}

		db[user.ID] = user

		w.WriteHeader(http.StatusCreated)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type User struct {
	Username string
	ID int64 `json:"id,string"` // diz pro go transformar esse campo em string para json e apelidá-lo de "id" ao invés de "ID"
	Role string
	Password string `json:"-"` // n considera esse campo para a bilioteca json nao expor senhas
}

func main() {
	r := chi.NewMux()

	r.Use(middleware.Logger)
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)

	// banco de dados in memory
	db := map[int64]User {
		1 : {
			Username: "admin",
			ID: 1,
			Password: "admin",
			Role: "admin",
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
		r.Post("/user", handlePostUser)
	})

	if err := http.ListenAndServe(":8080", r); err!= nil {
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
		if ok {
			data, err := json.Marshal(user)
			if err != nil {
				panic(err)
			}

			_, _ = w.Write(data)
		}
	}
}

func handlePostUser(w http.ResponseWriter, r *http.Request) {

}
package main

import (
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/intamyuto/http-service/internal/handler"
	"github.com/intamyuto/http-service/internal/middleware"
)

const defaultAddr = ":8080"

func main() {
	addr, ok := os.LookupEnv("HTTP_ADDR")
	if !ok {
		addr = defaultAddr
	}

	mux := chi.NewRouter()

	mux.Use(middleware.RequestId)
	mux.Use(middleware.AccessLog)
	mux.Use(middleware.Recover)

	mux.Handle("/", handler.RootHandler{})
	mux.HandleFunc("/echo", handler.Echo)
	mux.Get("/healthz", handler.Healthz)
	mux.Get("/users", handler.ListUsers)
	mux.Post("/users", handler.CreateUser)
	mux.Get("/users/{user_id}", handler.GetUser)
	mux.Put("/users/{user_id}", handler.UpdateUser)
	mux.Delete("/users/{user_id}", handler.DeleteUser)

	server := http.Server{
		Addr:    addr,
		Handler: mux,
	}

	log.Printf("server is listening on %s", addr)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

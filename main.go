package main

import (
	"context"
	"log"
	"os"
	"websokets-rest/handlers"
	"websokets-rest/middleware"
	"websokets-rest/server"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	PORT := os.Getenv("PORT")
	JWT_SECRET := os.Getenv("JWT_SECRET")
	DATABASE_URL := os.Getenv("DATABASE_URL")

	s, err := server.NewServer(context.Background(), &server.Config{
		JWTSecret: JWT_SECRET,
		Port:      PORT,
		DBUrl:     DATABASE_URL,
	})

	if err != nil {
		log.Fatal(err)
	}

	s.Start(BaindRoutes)

}

func BaindRoutes(s server.Server, r *mux.Router) {
	api := r.PathPrefix("/api/v1").Subrouter()

	api.Use(middleware.CheckAuthMiddleware(s))
	r.HandleFunc("/", handlers.HomeHandler(s)).Methods("GET")
	r.HandleFunc("/singup", handlers.SignUpHandler(s)).Methods("POST")
	r.HandleFunc("/login", handlers.Login(s)).Methods("POST")
	api.HandleFunc("/me", handlers.MeHandler(s)).Methods("GET")

	api.HandleFunc("/posts", handlers.InsertPostHandler(s)).Methods("POST")
	api.HandleFunc("/posts", handlers.ListPostHandler(s)).Methods("GET")
	api.HandleFunc("/posts/{id}", handlers.GetPostById(s)).Methods("GET")
	api.HandleFunc("/posts/{id}", handlers.UpdatePostHandler(s)).Methods("PUT")
	api.HandleFunc("/posts/{id}", handlers.DeletePostHandler(s)).Methods("DELETE")

	r.HandleFunc("/ws", s.Hub().HandleWebSocket)

}

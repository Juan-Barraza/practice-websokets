package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"websokets-rest/db"
	"websokets-rest/repository"
	"websokets-rest/websocket"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

type Config struct {
	Port      string
	JWTSecret string
	DBUrl     string
}

type Server interface {
	Config() *Config
	Hub() *websocket.Hub
}

type Broker struct {
	config *Config
	router *mux.Router
	hub    *websocket.Hub
}

func (b *Broker) Config() *Config {
	return b.config
}

func (b *Broker) Hub() *websocket.Hub {
	return b.hub
}

func NewServer(ctx context.Context, config *Config) (*Broker, error) {
	if config.Port == "" {
		return nil, errors.New("port is requiere")
	}

	if config.JWTSecret == "" {
		return nil, errors.New("jWTSecret is requiere")
	}
	if config.DBUrl == "" {
		return nil, errors.New("dBUrl is requiere")
	}
	return &Broker{
		config: config,
		router: mux.NewRouter(),
		hub:    websocket.NewHub(),
	}, nil
}

func (b *Broker) Start(binder func(s Server, r *mux.Router)) {
	b.router = mux.NewRouter()
	binder(b, b.router)
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: false,
	})
	handler := c.Handler(b.router)
	repo, err := db.NewPostgresRepository(b.config.DBUrl)
	if err != nil {
		log.Fatal(err)
	}
	go b.hub.Run()
	repository.SetRepository(repo)
	log.Println("Strarting server on port", b.config.Port)
	if err := http.ListenAndServe(":"+b.config.Port, handler); err != nil {
		log.Fatal("ListenAndServer: ", err)
	}
}

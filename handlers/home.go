package handlers

import (
	"encoding/json"
	"net/http"
	"websokets-rest/server"
)

type HomeResponse struct {
	Message string `json:"message"`
	Status  bool   `json:"status"`
}

func HomeHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(HomeResponse{
			Message: "Welcome to home",
			Status:  true,
		})
	}
}

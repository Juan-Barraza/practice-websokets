package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"websokets-rest/models"
	"websokets-rest/repository"
	"websokets-rest/server"

	"github.com/gorilla/mux"
)

type PostRequest struct {
	PostContent string `json:"post_content"`
}

func InsertPostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request PostRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		claims, ok := r.Context().Value("claims").(*models.AppClaims)
		if !ok {
			http.Error(w, "unable to get claims from context", 500)
			return
		}
		post := &models.Post{
			PostContent: request.PostContent,
			UserId:      claims.UserId,
		}

		if err := repository.InsertPost(r.Context(), post); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		var postMessage = models.WebSocketMessage{
			Type:    "Post_Created",
			Payload: post,
		}
		s.Hub().Broadcast(postMessage, nil)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"message": "post created successfull"})
	}
}

func GetPostById(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := mux.Vars(r)
		idString := params["id"]
		id, err := strconv.Atoi(idString)
		if err != nil {
			http.Error(w, "error parse", 500)
			return
		}

		post, err := repository.GetPostById(r.Context(), int64(id))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(post)
	}
}

func UpdatePostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := mux.Vars(r)
		idString := params["id"]
		id, err := strconv.Atoi(idString)
		if err != nil {
			http.Error(w, "error parse", 500)
			return
		}

		var request PostRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}

		claims, ok := r.Context().Value("claims").(*models.AppClaims)
		if !ok {
			http.Error(w, "unable to get claims from context", 500)
			return
		}
		post := &models.Post{
			Id:          int64(id),
			PostContent: request.PostContent,
			UserId:      claims.UserId,
		}

		if err := repository.UpdatePost(r.Context(), post); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(map[string]string{"message": "post updateded successfull"})
	}
}

func DeletePostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := mux.Vars(r)
		idString := params["id"]
		id, err := strconv.Atoi(idString)
		if err != nil {
			http.Error(w, "error parse", 500)
			return
		}

		claims, ok := r.Context().Value("claims").(*models.AppClaims)
		if !ok {
			http.Error(w, "unable to get claims from context", 500)
			return
		}

		if err := repository.DeletePost(r.Context(), int64(id), claims.UserId); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(204)
		json.NewEncoder(w).Encode(map[string]string{"message": "post removed successfull"})
	}
}

func ListPostHandler(s server.Server) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		pageString := r.URL.Query().Get("page")
		limitString := r.URL.Query().Get("limit")
		var page = uint64(0)
		var limit = uint64(0)
		if pageString != "" {
			page, err = strconv.ParseUint(pageString, 10, 64)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		if limitString != "" {
			limit, err = strconv.ParseUint(limitString, 10, 64)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
		}
		posts, err := repository.ListPost(r.Context(), limit, page)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(posts)
	}
}

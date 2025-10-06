package middleware

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"websokets-rest/models"
	"websokets-rest/server"

	"github.com/golang-jwt/jwt/v4"
)

var (
	NO_AUTH_NEEDED = map[string]bool{
		"/":       true,
		"/login":  true,
		"/singup": true,
	}
)

func shouldCheckToken(route string) bool {
	// for _, p := range NO_AUTH_NEEDED {
	// 	if strings.Contains(route, p) {
	// 		return false
	// 	}
	// }
	if NO_AUTH_NEEDED[route] {
		return false
	}
	return true
}

func CheckAuthMiddleware(s server.Server) func(h http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !shouldCheckToken(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			tokenString := strings.TrimSpace(r.Header.Get("Authorization"))

			if tokenString == "" {
				http.Error(w, "authorization header required", 401)
				return
			}

			token, err := jwt.ParseWithClaims(tokenString, &models.AppClaims{}, func(t *jwt.Token) (interface{}, error) {
				// Validar el método de firma
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(s.Config().JWTSecret), nil
			})

			if err != nil {
				log.Println("Token parse error:", err)
				http.Error(w, "invalid token", 401)
				return
			}

			// Validar claims y agregar al contexto
			if claims, ok := token.Claims.(*models.AppClaims); ok && token.Valid {
				ctx := context.WithValue(r.Context(), "claims", claims)
				next.ServeHTTP(w, r.WithContext(ctx))
			} else {
				http.Error(w, "invalid token claims", 401)
				return
			}
		})
	}
}

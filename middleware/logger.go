package middleware

import (
	"net/http"

	zlog "github.com/rs/zerolog/log"
)

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		zlog.Info().Str("Path", r.URL.Path).Msg("API called")
		next.ServeHTTP(w, r)
	})
}

package middleware

import (
	"net/http"
)

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allows all domains to access the resource
		w.Header().Add("Access-Control-Allow-Origin", "*")
		// Specifies the HTTP methods allowed when accessing the resource
		w.Header().Add("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// Specifies the headers allowed when making the actual request
		w.Header().Add("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// Indicates whether the response to the request can be exposed when the credentials flag is true
		w.Header().Add("Access-Control-Allow-Credentials", "true")
		next.ServeHTTP(w, r)
	})
}

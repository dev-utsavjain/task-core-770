package middleware

import "net/http"

func Chain(handler http.Handler) http.Handler {
	handler = RecoveryMiddleware(handler)
	handler = LoggingMiddleware(handler)
	handler = CORSMiddleware(handler)
	return handler
}

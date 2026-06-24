package http

import "net/http"

// AuthStub passes through — wire real auth here.
func AuthStub(next http.Handler) http.Handler {
	return next
}

package http

import (
	"bytes"
	"context"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
	"github.com/go-chi/chi/v5"

	"live-coding/internal/response"
)

func ValidationMiddleware(doc *openapi3.T) (func(http.Handler) http.Handler, error) {
	router, err := legacy.NewRouter(doc)
	if err != nil {
		return nil, err
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			route, pathParams, err := router.FindRoute(r)
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}
			reqInput := &openapi3filter.RequestValidationInput{
				Request:    r,
				Route:      route,
				PathParams: pathParams,
				Options:    &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc},
			}
			if err := openapi3filter.ValidateRequest(context.Background(), reqInput); err != nil {
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

func LoadOpenAPIDoc(yaml []byte) (*openapi3.T, error) {
	loader := openapi3.NewLoader()
	doc, err := loader.LoadFromData(yaml)
	if err != nil {
		return nil, err
	}
	return doc, doc.Validate(context.Background())
}

// ValidateJSONResponse checks response body against schema (for tests).
func ValidateJSONResponse(doc *openapi3.T, method, path string, status int, body []byte) error {
	router, err := legacy.NewRouter(doc)
	if err != nil {
		return err
	}
	req, _ := http.NewRequest(method, path, nil)
	route, params, err := router.FindRoute(req)
	if err != nil {
		return err
	}
	reqInput := &openapi3filter.RequestValidationInput{Request: req, Route: route, PathParams: params}
	respInput := &openapi3filter.ResponseValidationInput{
		RequestValidationInput: reqInput,
		Status:                 status,
		Header:                 http.Header{"Content-Type": []string{"application/json"}},
		Body:                   nopCloser{bytes.NewBuffer(body)},
	}
	return openapi3filter.ValidateResponse(context.Background(), respInput)
}

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

// DemoRoutesRegistered returns true if demo routes exist (generality test).
func DemoRoutesRegistered(r chi.Router) bool {
	found := false
	_ = chi.Walk(r, func(m, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if m == "GET" && route == "/api/v1/items" {
			found = true
		}
		return nil
	})
	return found
}

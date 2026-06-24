package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"strings"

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
				if fields := ParseOpenAPIRequestError(err); len(fields) > 0 {
					response.ValidationError(w, fields)
					return
				}
				response.Error(w, http.StatusBadRequest, err.Error())
				return
			}
			next.ServeHTTP(w, r)
		})
	}, nil
}

// ParseOpenAPIRequestError maps kin-openapi validation errors to field messages.
func ParseOpenAPIRequestError(err error) map[string]string {
	fields := map[string]string{}
	collectSchemaErrors(err, fields)
	return fields
}

func collectSchemaErrors(err error, fields map[string]string) {
	var reqErr *openapi3filter.RequestError
	if errors.As(err, &reqErr) && reqErr.Err != nil {
		collectSchemaErrors(reqErr.Err, fields)
		return
	}
	var schemaErr *openapi3.SchemaError
	if errors.As(err, &schemaErr) {
		key := jsonPointerField(schemaErr.JSONPointer())
		if key == "" {
			return
		}
		fields[key] = schemaMessage(schemaErr, key)
		return
	}
	var multi openapi3.MultiError
	if errors.As(err, &multi) {
		for _, e := range multi {
			collectSchemaErrors(e, fields)
		}
	}
}

func jsonPointerField(ptr []string) string {
	if len(ptr) == 0 {
		return ""
	}
	return ptr[len(ptr)-1]
}

func schemaMessage(err *openapi3.SchemaError, field string) string {
	reason := err.Reason
	if reason == "" && err.Origin != nil {
		reason = err.Origin.Error()
	}
	switch {
	case containsAny(reason, "minimum", "minLength", "required property", "is missing"):
		return "required"
	case field == "severity" && containsAny(reason, "enum", "one of"):
		return "must be one of: critical, high, medium, low"
	case field == "title" && containsAny(reason, "maxLength"):
		return "must be at most 255 characters"
	case containsAny(reason, "format", "uuid"):
		return "must be a valid UUID"
	default:
		if reason != "" {
			return reason
		}
		return "invalid"
	}
}

func containsAny(s string, subs ...string) bool {
	lower := strings.ToLower(s)
	for _, sub := range subs {
		if strings.Contains(lower, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

func WriteValidationError(w http.ResponseWriter, fields map[string]string) {
	response.ValidationError(w, fields)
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

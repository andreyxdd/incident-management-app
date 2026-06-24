package http

import (
	"net/http"

	"github.com/swaggest/swgui/v5emb"
)

func MountSwagger(r chiRouter, enabled bool) {
	if !enabled {
		return
	}
	r.Get("/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openapiBytes())
	})
	r.Mount("/swagger/", v5emb.New("Live Coding API", "/openapi.yaml", "/swagger/"))
}

type chiRouter interface {
	Get(pattern string, handlerFn http.HandlerFunc)
	Mount(pattern string, handler http.Handler)
}

func openapiBytes() []byte {
	return openapiYAML
}

var openapiYAML []byte

func SetOpenAPIYAML(b []byte) {
	openapiYAML = b
}

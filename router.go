// Package mux is a minimal Gorilla Mux-style HTTP router clone.
package mux

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// HandlerFunc is an HTTP handler function.
type HandlerFunc func(http.ResponseWriter, *http.Request)

type route struct {
	method   string
	segments []string
	handler  HandlerFunc
}

// Router dispatches requests to registered method+pattern handlers.
type Router struct {
	routes []route
}

// NewRouter returns an empty router.
func NewRouter() *Router { return &Router{} }

// HandleFunc registers a handler for method and pattern. Pattern segments
// beginning with ':' or wrapped in '{}' are captured as path parameters.
func (r *Router) HandleFunc(method, pattern string, h HandlerFunc) {
	r.routes = append(r.routes, route{
		method:   strings.ToUpper(method),
		segments: split(pattern),
		handler:  h,
	})
}

// ServeHTTP implements http.Handler.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("X-Request-Id", uuid.NewString())
	path := split(req.URL.Path)
	for _, rt := range r.routes {
		if rt.method != req.Method {
			continue
		}
		params, ok := match(rt.segments, path)
		if !ok {
			continue
		}
		ctx := req.Context()
		for k, v := range params {
			ctx = context.WithValue(ctx, ctxKey(k), v)
		}
		rt.handler(w, req.WithContext(ctx))
		return
	}
	http.NotFound(w, req)
}

type ctxKey string

// Param returns the captured path parameter name for req.
func Param(req *http.Request, name string) string {
	v, _ := req.Context().Value(ctxKey(name)).(string)
	return v
}

func split(p string) []string {
	p = strings.Trim(p, "/")
	if p == "" {
		return nil
	}
	return strings.Split(p, "/")
}

func match(pattern, path []string) (map[string]string, bool) {
	if len(pattern) != len(path) {
		return nil, false
	}
	params := map[string]string{}
	for i, seg := range pattern {
		if strings.HasPrefix(seg, ":") {
			params[seg[1:]] = path[i]
		} else if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			params[seg[1:len(seg)-1]] = path[i]
		} else if seg != path[i] {
			return nil, false
		}
	}
	return params, true
}

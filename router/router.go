package router

import (
	"net/http"

	"github.com/gagansingh3785/typio-service/handlers"
	"github.com/gagansingh3785/typio-service/registry"
	"github.com/gorilla/mux"
)

type RouterOption interface {
	Apply(router *mux.Router)
}

type RouterOptionFunc func(router *mux.Router)

func (f RouterOptionFunc) Apply(router *mux.Router) {
	f(router)
}

func WithPingRoute() RouterOptionFunc {
	return func(r *mux.Router) {
		r.HandleFunc("/ping", handlers.PingHandler())
	}
}

func WithOptionsHandler() RouterOptionFunc {
	return func(r *mux.Router) {
		r.PathPrefix("/").HandlerFunc(handlers.OptionsHandler()).Methods(http.MethodOptions)
	}
}

func WithMiddlewares(mfs ...mux.MiddlewareFunc) RouterOptionFunc {
	return func(r *mux.Router) {
		for _, f := range mfs {
			r.Use(f)
		}
	}
}

func WithExternalRoutes(svcRegistry *registry.ServiceRegistry) RouterOptionFunc {
	return func(r *mux.Router) {
		// paragraph routes
		r.HandleFunc("/v1/paragraphs", handlers.ParagraphsV1Handler(svcRegistry)).Methods(http.MethodGet)

		// room routes
		// create room
		r.HandleFunc("/v1/rooms", handlers.CreateRoomV1Handler(svcRegistry)).Methods(http.MethodPost)

		// join room
		r.HandleFunc("/v1/rooms/{roomId}/join", handlers.JoinRoomV1Handler(svcRegistry)).Methods(http.MethodPost)
	}
}

func NewRouterWithOptions(options ...RouterOption) *mux.Router {
	router := mux.NewRouter()

	for _, option := range options {
		option.Apply(router)
	}

	return router
}

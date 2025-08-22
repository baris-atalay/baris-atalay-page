package routes

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/middlewares"
	"github.com/baris-atalay/baris-atalay-page/web/services"
	"github.com/gorilla/mux"
)

func Setup(router *mux.Router) {
	router.HandleFunc("/", middlewares.Chain(services.Home, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/blog", middlewares.Chain(services.Blog, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/gallery", middlewares.Chain(services.Gallery, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/profile", middlewares.Chain(services.Profile, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/login", middlewares.Chain(services.Login, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/register", middlewares.Chain(services.Register, middlewares.Logging())).Methods("Get")
	router.HandleFunc("/todo", middlewares.Chain(services.Todo, middlewares.Logging())).Methods("Get")

	router.HandleFunc("/greeting/{name}", middlewares.Chain(services.Greeting, middlewares.Logging())).Methods("Get")

	fs := http.FileServer(http.Dir("web/assets/"))
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", fs))
}
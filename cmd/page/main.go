package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/baris-atalay/baris-atalay-page/web/routes"
	"github.com/gorilla/mux"
)

func main() {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		log.Printf("defaulting to port %s", port)
	}

	router := mux.NewRouter()
	
	routes.Setup(router)
	
	http.ListenAndServe(fmt.Sprintf(":%s", port), router)
}
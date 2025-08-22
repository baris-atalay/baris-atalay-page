package services

import (
	"io"
	"net/http"

	"github.com/gorilla/mux"
)

func Greeting(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		name := vars["name"]
		io.WriteString(w, "Hello " + name)
}
package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Todo(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("todo").Execute(w, nil)
}
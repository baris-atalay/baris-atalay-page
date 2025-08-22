package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Home(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("index").Execute(w, nil)
}
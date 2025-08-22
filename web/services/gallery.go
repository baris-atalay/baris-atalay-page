package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Gallery(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("gallery").Execute(w, nil)
}
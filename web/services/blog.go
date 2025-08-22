package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Blog(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("blog").Execute(w, nil)
}
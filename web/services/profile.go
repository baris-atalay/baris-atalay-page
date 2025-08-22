package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Profile(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("profile").Execute(w, nil)
}
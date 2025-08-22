package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Login(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("login").Execute(w, nil)
}
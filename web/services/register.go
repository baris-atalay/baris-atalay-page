package services

import (
	"net/http"

	"github.com/baris-atalay/baris-atalay-page/web/utils"
)

func Register(w http.ResponseWriter, r *http.Request) {
	utils.RenderTemplate("register").Execute(w, nil)
}
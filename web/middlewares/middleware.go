package middlewares

import "net/http"

type Middleware func(http.HandlerFunc) http.HandlerFunc

type StaticMiddleware func(http.Handler) http.Handler
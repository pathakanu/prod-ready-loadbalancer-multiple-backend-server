package server

import (
	"net/http"
)

// Backend interface defines a server with health checks
type Backend interface {
	Address() string
	IsAlive() bool
	Serve(w http.ResponseWriter, r *http.Request)
}
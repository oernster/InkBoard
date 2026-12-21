// Package web makes the one HTTP client every adapter shares.
package web

import (
	"net/http"

	"inkboard/internal/application"
)

// Client gives up on a request, its answer's body included, after
// application.SourceTimeout (NFR-NET-002).
func Client() *http.Client { return &http.Client{Timeout: application.SourceTimeout} }

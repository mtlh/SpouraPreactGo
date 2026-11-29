package funcs

import (
	"log"
	"net/http"
)

// ServerError logs the underlying error and sends a generic message to the
// client so database and implementation details are never exposed.
func ServerError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	http.Error(w, "Internal server error", http.StatusInternalServerError)
}

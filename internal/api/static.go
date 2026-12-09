package api

import (
	_ "embed"
	"net/http"
)

//go:embed placeholder.jpg
var placeholderJPG []byte

func ServePlaceholder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=604800")
	_, _ = w.Write(placeholderJPG)
}

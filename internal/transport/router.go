package transport

import (
	"net/http"
	"strings"

	"palm-drone-service/internal/estate"
)

func BuildRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/estate", estate.CreateEstate)

	mux.HandleFunc("/estate/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/estate/")
		parts := strings.Split(path, "/")

		if len(parts) < 2 {
			http.NotFound(w, r)
			return
		}

		id := parts[0]
		action := parts[1]

		switch action {
		case "tree":
			estate.AddTree(w, r, id)
		case "stats":
			estate.Stats(w, r, id)
		case "drone-plan":
			estate.DronePlan(w, r, id)
		default:
			http.NotFound(w, r)
		}
	})

	return mux
}

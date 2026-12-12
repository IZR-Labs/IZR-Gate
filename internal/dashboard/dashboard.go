package dashboard

import (
	"net/http"
	"os"
	"path/filepath"
)

func Handler(directory string) http.Handler {
	absoluteDirectory, err := filepath.Abs(directory)
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Dashboard directory is invalid", http.StatusInternalServerError)
		})
	}

	indexPath := filepath.Join(absoluteDirectory, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "Dashboard files were not found", http.StatusInternalServerError)
		})
	}

	files := http.FileServer(http.Dir(absoluteDirectory))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")

		if r.URL.Path == "/" {
			w.Header().Set("Cache-Control", "no-cache")
		}

		files.ServeHTTP(w, r)
	})
}

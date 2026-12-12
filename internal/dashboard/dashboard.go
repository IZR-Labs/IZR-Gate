package dashboard

import (
	"net/http"
	"os"
)

func Handler(directory string) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/", http.FileServer(http.Dir(directory)))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := os.Stat(directory + "/index.html"); err != nil {
			http.Error(w, "Dashboard files not found", http.StatusNotFound)
			return
		}

		mux.ServeHTTP(w, r)
	})
}

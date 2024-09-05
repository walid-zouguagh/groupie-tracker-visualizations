package functions

import (
	"net/http"
	"os"
	"strings"
)

func Handlefileserver(handle http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := os.Open("./static" + r.URL.Path)
		if os.IsNotExist(err) || strings.HasSuffix(r.URL.Path, "/") {
			MessageError(w, r, http.StatusNotFound, "HTTP status 404: Page Not Found!")
			return
		}
		handle.ServeHTTP(w, r)
	})
}

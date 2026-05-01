package httpapi

import "net/http"

func Routes() http.Handler {
	mux := http.NewServeMux()

	// TODO: añade al menos /health y /users.
	return mux
}

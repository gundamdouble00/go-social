package api

import "net/http"

func (a *APIServer) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok, have a nice day"))
}

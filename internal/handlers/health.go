package handlers

import ( 
	"net/http"
)

func Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json") //set first, as writeHeader sends *flushes* Header
	w.WriteHeader(http.StatusOK)

	w.Write([]byte(`{"status": "okay"}`))
}

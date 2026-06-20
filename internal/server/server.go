package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"gitlab.com/endekasoft/defanger/internal/defang"
)

func Start(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api", handleAPI)
	mux.HandleFunc("GET /{$}", handleUI)

	addr := fmt.Sprintf(":%d", port)
	log.Printf("defanger listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func handleAPI(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing q param"})
		return
	}

	result, err := defang.Defang(q)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, result)
}

func handleUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, uiHTML)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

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
	var entries []string
	for _, q := range r.URL.Query()["q"] {
		if q != "" {
			entries = append(entries, q)
		}
	}
	if len(entries) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing q param"})
		return
	}

	if len(entries) == 1 {
		result, err := defang.Defang(entries[0])
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, result)
		return
	}

	results := make([]defang.Result, 0, len(entries))
	for _, q := range entries {
		result, err := defang.Defang(q)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		results = append(results, result)
	}
	writeJSON(w, http.StatusOK, results)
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

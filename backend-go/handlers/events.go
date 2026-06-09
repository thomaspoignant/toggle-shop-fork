package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func TrackEvent(w http.ResponseWriter, r *http.Request) {
	var attributes map[string]any
	if err := json.NewDecoder(r.Body).Decode(&attributes); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	log.Printf("feature_flag.track: %v", attributes)
	w.WriteHeader(http.StatusAccepted)
}

func EvaluateEvent(w http.ResponseWriter, r *http.Request) {
	var attributes map[string]any
	if err := json.NewDecoder(r.Body).Decode(&attributes); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	log.Printf("feature_flag.evaluation: %v", attributes)
	w.WriteHeader(http.StatusAccepted)
}

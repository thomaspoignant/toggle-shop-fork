package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

type cartItem struct {
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

type orderRequest struct {
	Items []cartItem `json:"items"`
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order orderRequest
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	total := 0.0
	for _, item := range order.Items {
		total += item.Price * float64(item.Quantity)
	}

	log.Printf("Order received: %d items, total: %.2f", len(order.Items), total)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Order received successfully"})
}

package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/open-feature/go-sdk/openfeature"
	"github.com/open-feature/toggle-shop/backend-go/db"
	"github.com/open-feature/toggle-shop/backend-go/featureflags"
)

func ListProducts(w http.ResponseWriter, r *http.Request) {
	targetingKey := r.Header.Get("x-targeting-key")
	ctx := db.WithTargetingKey(r.Context(), targetingKey)

	database, err := db.GetConnection(ctx, targetingKey)
	if err != nil {
		http.Error(w, "failed to get database connection", http.StatusInternalServerError)
		return
	}

	products, err := database.List(ctx, "products")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, product := range products {
		// call the product-price-raise feature flag to retrieve the value of the raise percentage
		// and raise the price of the product by the percentage
		// Here we are using a float value for the feature flag.
		raisePercent := featureflags.Client.Float(ctx, "product-price-raise", 0, openfeature.NewEvaluationContext(targetingKey, nil))
		product.Price += product.Price * (raisePercent / 100)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func GetProduct(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "productId")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid product id", http.StatusBadRequest)
		return
	}

	targetingKey := r.Header.Get("x-targeting-key")
	ctx := db.WithTargetingKey(r.Context(), targetingKey)

	database, err := db.GetConnection(ctx, targetingKey)
	if err != nil {
		http.Error(w, "failed to get database connection", http.StatusInternalServerError)
		return
	}

	product, err := database.Get(ctx, "products", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if product == nil {
		http.Error(w, "product not found", http.StatusNotFound)
		return
	}

	// call the product-price-raise feature flag to retrieve the value of the raise percentage
	// and raise the price of the product by the percentage
	// Here we are using a float value for the feature flag.
	raisePercent := featureflags.Client.Float(ctx, "product-price-raise", 0, openfeature.NewEvaluationContext(targetingKey, nil))
	product.Price += product.Price * (raisePercent / 100)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(product)
}

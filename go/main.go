package main

import (
	"log"
	"net/http"
)

func newRouter(store *ProductStore) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	mux.HandleFunc("GET /products", listProductsHandler(store))
	mux.HandleFunc("POST /products", createProductHandler(store))

	mux.HandleFunc("GET /products/{id}", getProductHandler(store))
	mux.HandleFunc("PUT /products/{id}", updateProductHandler(store))
	mux.HandleFunc("DELETE /products/{id}", deleteProductHandler(store))

	mux.HandleFunc("GET /openapi.json", openapiHandler)
	mux.HandleFunc("GET /swagger", swaggerUIHandler)

	return mux
}

func main() {
	store := NewProductStore()
	mux := newRouter(store)

	log.Println("Listening on http://localhost:5004")
	if err := http.ListenAndServe(":5004", mux); err != nil {
		log.Fatal(err)
	}
}

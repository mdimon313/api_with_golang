package cmd

import (
	"ecommerce/global_route"
	"ecommerce/handlers"
	"fmt"
	"net/http"
)

func Serve() {
	mux := http.NewServeMux()
	mux.Handle("GET /products", http.HandlerFunc(handlers.GetProducts))
	mux.Handle("POST /products", http.HandlerFunc(handlers.CreateProduct))
	mux.Handle("GET /products/{id}", http.HandlerFunc(handlers.GetProductById))

	fmt.Println("Server running on: 8000")

	err := http.ListenAndServe(":8000", global_route.GlobalRouter(mux))

	if err != nil {
		fmt.Println("Error Starting the server ", err)
	}
}

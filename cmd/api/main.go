package main

import (
	"fmt"
	"github.com/Godofin/ecommerce-api-go/internal/database"
	"github.com/Godofin/ecommerce-api-go/internal/handlers"
	"log"
	"net/http"
)

func main() {
	// Inicializa o banco de dados
	database.InitDB()
	defer database.DB.Close()

	// Rotas
	http.HandleFunc("/register", handlers.Register)
	http.HandleFunc("/login", handlers.Login)

	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetProducts(w, r)
		case http.MethodPost:
			handlers.CreateProduct(w, r)
		default:
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			handlers.DeleteProduct(w, r)
		} else {
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/site-config", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetSiteConfig(w, r)
		case http.MethodPost:
			handlers.UpdateSiteConfig(w, r)
		default:
			http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		}
	})

	// Servidor
	port := ":8080"
	fmt.Printf("Servidor de e-commerce rodando em http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

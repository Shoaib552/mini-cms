package main

import (
	"log"
	"net/http"

	"mini-cms/internal/database"
	"mini-cms/internal/handlers"

	"github.com/go-chi/chi/v5"
)

func main() {
	db := database.InitDB()
	router := chi.NewRouter()

	router.Get("/api/pages", handlers.GetPages(db))
	router.Post("/api/pages", handlers.CreatePage(db))
	router.Get("/api/pages/{id}", handlers.GetPage(db))
	router.Put("/api/pages/{id}", handlers.UpdatePage(db))
	router.Delete("/api/pages/{id}", handlers.DeletePage(db))

	router.Handle("/*", http.FileServer(http.Dir("./web/admin")))

	log.Println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", router)
}

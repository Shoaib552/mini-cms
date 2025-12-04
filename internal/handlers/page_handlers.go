package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"mini-cms/internal/models"

	"github.com/go-chi/chi/v5"
)

func GetPages(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, title, slug, content FROM pages")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var pages []models.Page

		for rows.Next() {
			var p models.Page
			rows.Scan(&p.ID, &p.Title, &p.Slug, &p.Content)
			pages = append(pages, p)
		}

		json.NewEncoder(w).Encode(pages)
	}
}

func CreatePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p models.Page
		json.NewDecoder(r.Body).Decode(&p)

		_, err := db.Exec("INSERT INTO pages (title, slug, content) VALUES (?, ?, ?)",
			p.Title, p.Slug, p.Content)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(201)
	}
}

func GetPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		row := db.QueryRow("SELECT id, title, slug, content FROM pages WHERE id = ?", id)

		var p models.Page
		err := row.Scan(&p.ID, &p.Title, &p.Slug, &p.Content)

		if err != nil {
			http.Error(w, "Page not found", 404)
			return
		}

		json.NewEncoder(w).Encode(p)
	}
}

func UpdatePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		var p models.Page
		json.NewDecoder(r.Body).Decode(&p)

		_, err := db.Exec("UPDATE pages SET title=?, slug=?, content=? WHERE id=?",
			p.Title, p.Slug, p.Content, id)

		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		w.WriteHeader(200)
	}
}

func DeletePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		db.Exec("DELETE FROM pages WHERE id=?", id)
		w.WriteHeader(200)
	}
}

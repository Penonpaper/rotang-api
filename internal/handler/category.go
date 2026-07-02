package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CategoryStats struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	ProductsCount int    `json:"product_count"`
}

func (h *Handler) GetAllCategories(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`
	SELECT id, name
	FROM categories
	
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var categories []Category
	for rows.Next() {
		var c Category
		err = rows.Scan(&c.ID, &c.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		categories = append(categories, c)
	}

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(categories)

}

func (h *Handler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	categoryID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid convert to int", http.StatusBadRequest)
		return
	}

	var category Category
	err = h.db.QueryRow(
		`SELECT id, name
	FROM categories
	WHERE id = $1
	`, categoryID).Scan(&category.ID, &category.Name)

	if err != nil {
		http.Error(w, "Category not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(category)

}

// POST

func (h *Handler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category Category

	err := json.NewDecoder(r.Body).Decode(&category)

	if err != nil {
		http.Error(w, "Invalid decode", http.StatusBadRequest)
		return
	}
	if category.Name == "" {
		http.Error(w, "Category name not found", http.StatusNotFound)
		return
	}

	var id int
	err = h.db.QueryRow(
		`INSERT INTO categories(name)
	VALUES ($1)
	RETURNING id
	`, category.Name).Scan(&id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	category.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(category)

}

func (h *Handler) CategoriesStats(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query(
		`SELECT c.id, c.name, COUNT(p.id) as product_count
	FROM categories c
	LEFT JOIN products p ON c.id = p.category_id
	GROUP BY c.id, c.name
	ORDER BY product_count DESC
	`)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var categories []CategoryStats

	for rows.Next() {
		var c CategoryStats
		err = rows.Scan(&c.ID, &c.Name, &c.ProductsCount)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		categories = append(categories, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)

}

package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type Product struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	CategoryID int    `json:"category_id"`
	Quantity   int    `json:"quantity"`
}

// GET

func (h *Handler) ListProducts(w http.ResponseWriter, r *http.Request) {

	// Строим запрос
	rows, err := h.db.Query(
		`SELECT p.id, p.name, p.quantity, p.price FROM products p`)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity)
		products = append(products, p)
	}
	log.Logger.Println("Отправлен список пользователей")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

func (h *Handler) GetProductById(w http.ResponseWriter, r *http.Request) {

	id := mux.Vars(r)["id"]

	productID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid product id", http.StatusBadRequest)
	}
	var p Product

	err = h.db.QueryRow(`SELECT id, name, price, quantity, category_id FROM products WHERE id = $1`, productID).Scan(&p.ID, &p.Name, &p.Price, &p.Quantity, &p.CategoryID)

	if err != nil {

		// Проверка если запись не найдена
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Invalid server error", http.StatusInternalServerError)
		return
	}
	log.Logger.Println("Отправлен продукт по ID")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)

}

// POST

func (h *Handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var p Product

	err := json.NewDecoder(r.Body).Decode(&p)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	err = h.db.QueryRow(`
	INSERT INTO products(name, price, quantity, category_id)
	VALUES ($1, $2, $3, $4) RETURNING id`,
		p.Name, p.Price, p.Quantity, p.CategoryID).Scan(&p.ID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	log.Logger.Println("Создание продукта")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// Update

func (h *Handler) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	productID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Invalid product id", http.StatusBadRequest)
		return
	}
	var p Product

	// Читаем с запроса данные и декодируем в переменную
	err = json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid JSON decode", http.StatusBadRequest)
		return
	}

	if p.Name == "" {
		http.Error(w, "Name not found", http.StatusBadRequest)
		return
	}

	if p.Price < 0 {
		http.Error(w, "Price cannot be negative", http.StatusBadRequest)
		return
	}
	if p.Quantity < 0 {
		http.Error(w, "Quantity cannot be negative", http.StatusBadRequest)
		return
	}

	result, err := h.db.Exec(`
	UPDATE products
	SET name = $1, price = $2, quantity = $3, category_id = $4
	WHERE id = $5`, p.Name, p.Price, p.Quantity, p.CategoryID, productID)

	if err != nil {
		http.Error(w, "Request error(UPDATE)", http.StatusBadRequest)
		return
	}

	rowsaffect, err := result.RowsAffected()
	if err != nil {
		http.Error(w, "Cannot get rows affected", http.StatusInternalServerError)
		return
	}
	if rowsaffect == 0 {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}

	p.ID = productID
	log.Logger.Println("Товар обновлен")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// Filter
func (h *Handler) SearchByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		http.Error(w, "Name not found", http.StatusBadRequest)
		return
	}
	searchpattern := "%" + name + "%"
	rows, err := h.db.Query(`
	SELECT name, price, quantity, category_id
	FROM products
	WHERE NAME ILIKE $1
	LIMIT 50`, searchpattern)

	if err != nil {
		http.Error(w, "Request error", http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		err := rows.Scan(&p.Name, &p.Price, &p.Quantity, &p.CategoryID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		products = append(products, p)
	}
	log.Logger.Println("Поиск по имени")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)

}

func (h *Handler) SeachByCategory(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	categoryID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Ivalid convert to int", http.StatusBadRequest)
		return
	}

	if categoryID < 0 {
		http.Error(w, "Category id cannot be negative", http.StatusBadRequest)
	}

	var products []Product
	rows, err := h.db.Query(`
	SELECT id, name, price, quantity
	FROM products
	WHERE category_id = $1`, categoryID)

	if err != nil {
		http.Error(w, "Request error", http.StatusBadRequest)
		return
	}

	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Price, &p.Quantity)

		products = append(products, p)
	}

	log.Logger.Println("Поиск по категории")

	w.Header().Set("Content-type", "application/json")
	json.NewEncoder(w).Encode(products)

}

// Sort by price

func (h *Handler) SortByPrice(w http.ResponseWriter, r *http.Request) {
	sortOrder := r.URL.Query().Get("order")

	sortOrder = strings.ToLower(sortOrder)
	if sortOrder != "asc" && sortOrder != "desc" {
		http.Error(w, "Invalid sort order. Use asc or desc", http.StatusBadRequest)
		return
	}

	query := fmt.Sprintf(`
	SELECT name, price, quantity FROM products
	ORDER BY price %s`, sortOrder)

	rows, err := h.db.Query(query)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer rows.Close()

	var products []Product

	for rows.Next() {
		var p Product
		err = rows.Scan(&p.Name, &p.Price, &p.Quantity)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		products = append(products, p)
	}

	log.Logger.Println("Сортировка по цене")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}

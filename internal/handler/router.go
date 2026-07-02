package handler

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (h *Handler) InitRoutes(r *mux.Router) {

	r.HandleFunc("/api/auth/register", h.Register).Methods(http.MethodPost)
	r.HandleFunc("/api/auth/login", h.Login).Methods(http.MethodPost)

	// Роуты для авторизованного юзера
	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(h.JWTMiddleWare)

	protected.HandleFunc("/products", h.ListProducts).Methods(http.MethodGet)
	protected.HandleFunc("/products/search", h.SearchByName).Methods(http.MethodGet)
	protected.HandleFunc("/products/sort/price", h.SortByPrice).Methods(http.MethodGet)
	protected.HandleFunc("/products/category/{id}", h.SeachByCategory).Methods(http.MethodGet)
	protected.HandleFunc("/products/{id}", h.GetProductById).Methods(http.MethodGet)

	protected.HandleFunc("/categories", h.GetAllCategories).Methods(http.MethodGet)
	protected.HandleFunc("/categories/stats", h.CategoriesStats).Methods(http.MethodGet)
	protected.HandleFunc("/categories/{id}", h.GetCategoryByID).Methods(http.MethodGet)

	protected.HandleFunc("/basket/items", h.AddToBasket).Methods(http.MethodPost)
	protected.HandleFunc("/basket", h.GetBasket).Methods(http.MethodGet)
	protected.HandleFunc("/order", h.CreateOrder).Methods(http.MethodPost)
	protected.HandleFunc("/orders/history", h.GetOrderHistory).Methods(http.MethodGet)

	// роуты для админа
	adminprotected := protected.PathPrefix("").Subrouter()
	adminprotected.Use(h.AdminMiddleware)

	adminprotected.HandleFunc("/product", h.CreateProduct).Methods(http.MethodPost)
	adminprotected.HandleFunc("/basket/items/{id}", h.DeleteById).Methods(http.MethodDelete)
	adminprotected.HandleFunc("/basket", h.ClearBasket).Methods(http.MethodDelete)
	adminprotected.HandleFunc("/products/{id}", h.UpdateProduct).Methods(http.MethodPut)
	adminprotected.HandleFunc("/categories", h.CreateCategory).Methods(http.MethodPost)
}

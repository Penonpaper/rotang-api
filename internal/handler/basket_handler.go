package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Penonpaper/site-app.git/internal/handler/middleware"
	"github.com/gorilla/mux"
)

type BasketItem struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
	Quantity  int    `json:"quantity"`
}

// Новая структура для get basket

type BasketResponse struct {
	Items      []BasketItem `json:"items"`
	TotalItems int          `json:"total_items"`
	TotalPrice int          `json:"total_price"`
}

func (h *Handler) AddToBasket(w http.ResponseWriter, r *http.Request) {
	// Получаем сессию
	session, err := middleware.Store.Get(r, "basket_session")
	if err != nil {
		http.Error(w, "Session failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var newItem BasketItem

	err = json.NewDecoder(r.Body).Decode(&newItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var items []BasketItem

	if cartData, ok := session.Values["items"].(string); ok && cartData != "" {
		err = json.Unmarshal([]byte(cartData), &items)
		if err != nil {
			http.Error(w, "Failed to parse basket data", http.StatusBadRequest)
			return
		}
	}

	productExists := false

	// Проходимся по старым товарам и про наличие товара
	for i := range items {
		if items[i].ProductID == newItem.ProductID {
			items[i].Quantity += newItem.Quantity
			productExists = true
			break
		}
	}
	if !productExists {
		items = append(items, newItem)
	}

	updatedCartData, err := json.Marshal(items)
	if err != nil {
		http.Error(w, "Failed to serialize basket", http.StatusInternalServerError)
		return
	}

	session.Values["items"] = string(updatedCartData)

	// Сохраняем сессию
	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Товар добавлен в корзину из ротанга",
	})

}

func (h *Handler) GetBasket(w http.ResponseWriter, r *http.Request) {

	session, err := middleware.Store.Get(r, "basket_session")
	if err != nil {
		http.Error(w, "Failed to get session: "+err.Error(), http.StatusInternalServerError)
		return
	}

	items := []BasketItem{}
	if cartData, ok := session.Values["items"].(string); ok && cartData != "" {
		err := json.Unmarshal([]byte(cartData), &items)
		if err != nil {
			http.Error(w, "Failed to ", http.StatusInternalServerError)
			return
		}
	}
	resultcount := 0
	resultprice := 0

	for i := range items {
		resultprice += items[i].Price * items[i].Quantity
		resultcount += items[i].Quantity
	}

	response := BasketResponse{
		Items:      items,
		TotalItems: resultcount,
		TotalPrice: resultprice,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func (h *Handler) DeleteById(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	session, err := middleware.Store.Get(r, "basket_session")
	if err != nil {
		http.Error(w, "Failed to get session"+err.Error(), http.StatusInternalServerError)
		return
	}

	var items []BasketItem

	if cartData, ok := session.Values["items"].(string); ok && cartData != "" {
		err = json.Unmarshal([]byte(cartData), &items)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	var updatedItems []BasketItem

	for _, item := range items {
		if item.ProductID != id {
			updatedItems = append(updatedItems, item)
		}
	}

	updatedCard, err := json.Marshal(updatedItems)
	if err != nil {
		http.Error(w, "Failed to convert JSON", http.StatusInternalServerError)
		return
	}

	// Сохраняем измененную куку

	session.Values["items"] = string(updatedCard)

	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Товар успешно удален из корзины",
	})
}

func (h *Handler) ClearBasket(w http.ResponseWriter, r *http.Request) {

	session, err := middleware.Store.Get(r, "basket_session")
	if err != nil {
		http.Error(w, "Failed to get session"+err.Error(), http.StatusInternalServerError)
		return
	}

	delete(session.Values, "items")

	err = session.Save(r, w)
	if err != nil {
		http.Error(w, "Failed to save session "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Корзины из ротанга очищена",
	})

}

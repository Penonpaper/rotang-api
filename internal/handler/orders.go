package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Penonpaper/site-app.git/internal/handler/middleware"
	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

type CreateOrder struct {
	UserName string `json:"user_name"`
}

type UpdateRequest struct {
	Status string `json:"status"`
}
type NewProduct struct {
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Quantity int    `json:"quantity"`
}

type HistoryOrder struct {
	OrderId    int          `json:"orderID"`
	TotalPrice int          `json:"total_price"`
	Status     string       `json:"status"`
	Created_at string       `json:"created_at"`
	Items      []NewProduct `json:"items"`
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	log.Logger.Println("Создание заказа")

	validEmail := r.Context().Value(UserEmailKey).(string)
	validID := r.Context().Value(UserIDKey).(string)

	session, err := middleware.Store.Get(r, "basket_session")
	if err != nil {
		http.Error(w, "Failed to get session: "+err.Error(), http.StatusBadRequest)
		return
	}

	var items []BasketItem
	if cartData, ok := session.Values["items"].(string); ok && cartData != "" {
		err = json.Unmarshal([]byte(cartData), &items)
		if err != nil {
			http.Error(w, "Failed to unmarshal cart: "+err.Error(), http.StatusBadRequest)
			return
		}
	}

	if len(items) == 0 {
		http.Error(w, "Cart cant be empty: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var req_order CreateOrder
	err = json.NewDecoder(r.Body).Decode(&req_order)
	if err != nil {
		http.Error(w, ""+err.Error(), http.StatusBadRequest)
		return
	}

	if req_order.UserName == "" {
		http.Error(w, "username cant be empty: ", http.StatusBadRequest)
		return
	}

	var TotalPrice int64

	for _, item := range items {
		TotalPrice += int64(item.Price) * int64(item.Quantity)
	}

	// Открытие sql транзакции
	ctx := context.Background()
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		http.Error(w, "Transaction failed: ", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	var OrderID int

	// Ошидаем ответ
	err = tx.QueryRowContext(ctx,
		`INSERT INTO orders(user_name, user_email, user_id total_price)
	 VALUES ($1, $2, $3, $4) RETURNING id`,
		req_order.UserName, validEmail, validID, TotalPrice,
	).Scan(&OrderID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	for _, item := range items {
		// Не ожидаем ответ
		_, err = tx.ExecContext(ctx, `
			INSERT INTO order_items (order_id, product_id, name, price, quantity)
			VALUES ($1, $2, $3, $4, $5)`,
			OrderID, item.ProductID, item.Name, item.Price, item.Quantity,
		)
		if err != nil {
			http.Error(w, "Failed to insert data: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
	// Применяем изменения в базе данных
	if err := tx.Commit(); err != nil {
		http.Error(w, "Failed to commit transaction: ", http.StatusInternalServerError)
		return
	}

	delete(session.Values, "items")
	_ = session.Save(r, w)

	log.Logger.Println("Успешное создание заказа")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "Заказ успешно оформлен",
		"order_id": string(OrderID),
	})

}

func (h *Handler) UpdateStatusOrder(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	orderID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Failed to convert to int: "+err.Error(), http.StatusInternalServerError)
		return
	}

	var UpdatedStatusRequest UpdateRequest
	err = json.NewDecoder(r.Body).Decode(&UpdatedStatusRequest)
	if err != nil {
		http.Error(w, "Failed to decode: "+err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = h.db.Exec(
		`UPDATE orders
		SET status = $1
		WHERE id = $2
		`, UpdatedStatusRequest.Status, orderID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Logger.Println("Обновление статуса заказа")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Товар успешно обновлен",
	})
}

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")

	if email == "" {
		http.Error(w, "Email cant be empty", http.StatusBadRequest)
		return
	}

	rows, err := h.db.Query(
		`SELECT o.id, o.total_price, o.status, o.created_at, oi.name, oi.price, oi.quantity
		FROM orders o
		LEFT JOIN order_items oi ON o.id = oi.order_id
		WHERE o.user_email = $1
		ORDER BY o.created_at DESC
		`, email)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	defer rows.Close()

	orders := make(map[int]*HistoryOrder)

	var ordersID []int

	for rows.Next() {
		var orderid int
		var totalprice int
		var status string
		var createdat string
		var item NewProduct
		err = rows.Scan(&orderid, &totalprice, &status, &createdat, &item.Name, &item.Price, &item.Quantity)

		if err != nil {
			http.Error(w, "Failed to Scan: "+err.Error(), http.StatusInternalServerError)
			return
		}

		if _, exists := orders[orderid]; !exists {
			orders[orderid] = &HistoryOrder{
				OrderId:    orderid,
				TotalPrice: totalprice,
				Status:     status,
				Created_at: createdat,
				Items:      []NewProduct{},
			}
			ordersID = append(ordersID, orderid)
		}
		orders[orderid].Items = append(orders[orderid].Items, item)
	}
	finallyorders := make([]HistoryOrder, len(orders))

	for _, id := range ordersID {
		finallyorders = append(finallyorders, *orders[id])
	}

	log.Logger.Println("Успешное получение истории заказов")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(finallyorders)

}

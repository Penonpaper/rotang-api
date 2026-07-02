package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Penonpaper/site-app.git/internal/config"
	"github.com/golang-jwt/jwt/v4"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
	//"github.com/Penonpaper/site-app.git/internal/handler"
)

var jwtKey = []byte(config.GetJWT("JWTSecret"))

type Claims struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}
type AuthRegister struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req AuthRegister
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Failed to decode data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	hashedpassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to hash"+err.Error(), http.StatusInternalServerError)
		return
	}

	_, err = h.db.Exec(
		`
	INSERT INTO users(name, email, password_hash)
	VALUES ($1, $2, $3)`, req.Name, req.Email, hashedpassword)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Logger.Println("Пользователь" + "name:" + req.Name + " email:" + req.Email + " успешно зарегистрировался")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Пользователь успешно зарегестрирован",
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req AuthRegister
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Failed to decode: "+err.Error(), http.StatusInternalServerError)
		return
	}
	var dbUserID int
	var dbPassword string
	var dbrole string
	err = h.db.QueryRow(
		`SELECT id, password_hash, role FROM users WHERE email = $1`, req.Email).Scan(&dbUserID, &dbPassword, &dbrole)

	if err != nil {
		http.Error(w, "Failed to get data from db: "+err.Error(), http.StatusUnauthorized)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(req.Password))

	if err != nil {
		http.Error(w, "Invalid passwords"+err.Error(), http.StatusUnauthorized)
		return
	}

	expTime := time.Now().Add(24 * time.Hour)
	Claims := &Claims{
		UserID: dbUserID,
		Email:  req.Email,
		Role:   dbrole,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		http.Error(w, "Failed to convert token"+err.Error(), http.StatusInternalServerError)
		return
	}
	log.Logger.Println("Пользователь" + "name:" + req.Name + " email:" + req.Email + " успешно зарегистрировался")

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"token": tokenString,
	})

}

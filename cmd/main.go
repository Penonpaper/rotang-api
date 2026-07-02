package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/Penonpaper/site-app.git/internal/config"
	"github.com/Penonpaper/site-app.git/internal/handler"
	"github.com/gorilla/mux"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.InitializeConfig()

	psqInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

	db, err := sql.Open("postgres", psqInfo)
	if err != nil {
		log.Fatal("Ошибки конфигурации БД:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("База данных недоступна:", err)
	}

	h := handler.NewHandler(db)
	r := mux.NewRouter()
	h.InitRoutes(r)

	log.Println("Starting server...")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}

}

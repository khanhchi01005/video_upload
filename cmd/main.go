package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"video_upload/internal/configs"
	"video_upload/internal/logic"
	"video_upload/internal/wiring"
)

func health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func main() {
	cfg, err := configs.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	expiresIn := time.Duration(cfg.Token.Expiration) * time.Second
	accountHandler, cleanup, err := wiring.InitializeAccountHandler(cfg.Database, logic.Cost, expiresIn)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	http.HandleFunc("GET /health", health)
	http.HandleFunc("POST /accounts", accountHandler.CreateAccount)
	http.HandleFunc("POST /sessions", accountHandler.CreateSession)
	http.HandleFunc("GET /accounts/me", accountHandler.GetAccount)
	http.HandleFunc("DELETE /sessions", accountHandler.DeleteSession)

	log.Println("server chạy ở cổng 8080")
	log.Println(http.ListenAndServe(":8080", nil))
}
package main

import (
	"log"
	"net/http"
	"os"
)

func newServerMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", HealthCheck)
	mux.HandleFunc("POST /register", RegisterUser)
	mux.HandleFunc("POST /login", LoginUser)

	mux.Handle("GET /users", AuthMiddleware(http.HandlerFunc(GetUsers)))
	mux.Handle("GET /rooms", AuthMiddleware(http.HandlerFunc(GetRooms)))
	mux.Handle("POST /rooms", AuthMiddleware(http.HandlerFunc(CreateRoom)))
	mux.Handle("GET /rooms/messages", AuthMiddleware(http.HandlerFunc(GetRoomMessages)))
	mux.Handle("POST /rooms/messages", AuthMiddleware(http.HandlerFunc(PostRoomMessage)))
	mux.Handle("POST /upload", AuthMiddleware(http.HandlerFunc(UploadFile)))

	return mux
}

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "app.db"
	}
	if err := InitDB(dbPath); err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer CloseDB()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}
	SetJWTSecret(secret)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Server is running on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, newServerMux()); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

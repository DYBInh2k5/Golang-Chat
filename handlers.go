package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func parseRoomID(r *http.Request) (int, error) {
	roomIDStr := r.URL.Query().Get("room_id")
	if roomIDStr == "" {
		return 0, errors.New("room_id is required")
	}

	roomID, err := strconv.Atoi(roomIDStr)
	if err != nil || roomID <= 0 {
		return 0, errors.New("room_id must be a positive integer")
	}

	return roomID, nil
}

func HealthCheck(w http.ResponseWriter, r *http.Request) {
	err := DBPing()
	status := "healthy"
	code := http.StatusOK
	if err != nil {
		status = "degraded"
		code = http.StatusServiceUnavailable
	}

	writeJSON(w, code, map[string]interface{}{
		"status": status,
		"time":   time.Now().Format(time.RFC3339),
	})
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := GetAllUsers()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot fetch users"})
		return
	}

	writeJSON(w, http.StatusOK, users)
}

func RegisterUser(w http.ResponseWriter, r *http.Request) {
	type registerRequest struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	user, err := CreateUser(req.Username, req.Email, req.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	token, err := GenerateToken(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot generate token"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "user registered",
		"user":    user,
		"token":   token,
	})
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	type loginRequest struct {
		Identifier string `json:"identifier"`
		Password   string `json:"password"`
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	user, err := AuthenticateUser(req.Identifier, req.Password)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	token, err := GenerateToken(user)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot generate token"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "login successful",
		"user":    user,
		"token":   token,
	})
}

func GetRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := GetAllRooms()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot fetch rooms"})
		return
	}

	writeJSON(w, http.StatusOK, rooms)
}

func CreateRoom(w http.ResponseWriter, r *http.Request) {
	type createRoomRequest struct {
		Name string `json:"name"`
	}

	var req createRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	room, err := AddRoom(req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "room created",
		"room":    room,
	})
}

func GetRoomMessages(w http.ResponseWriter, r *http.Request) {
	roomID, err := parseRoomID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	msgs, err := GetMessagesByRoomID(roomID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"messages": msgs})
}

func PostRoomMessage(w http.ResponseWriter, r *http.Request) {
	type postMessageRequest struct {
		RoomID  int    `json:"room_id"`
		Content string `json:"content"`
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "user not found in context"})
		return
	}

	var req postMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}

	message, err := AddMessage(req.RoomID, userID, req.Content)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "message posted",
		"data":    message,
	})
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "failed to parse multipart form"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file field is required"})
		return
	}
	defer file.Close()

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create uploads directory"})
		return
	}

	safeName := filepath.Base(header.Filename)
	safeName = strings.ReplaceAll(safeName, " ", "_")
	if safeName == "." || safeName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid filename"})
		return
	}

	outputName := fmt.Sprintf("%d_%s", time.Now().UnixNano(), safeName)
	outputPath := filepath.Join("uploads", outputName)

	dst, err := os.Create(outputPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to create file"})
		return
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save file"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message":   "file uploaded",
		"file_name": outputName,
		"size":      written,
		"path":      outputPath,
	})
}

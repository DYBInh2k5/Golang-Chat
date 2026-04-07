package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func setupTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	CloseDB()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	if err := InitDB(dbPath); err != nil {
		t.Fatalf("init db failed: %v", err)
	}
	SetJWTSecret("test-secret")

	t.Cleanup(func() {
		CloseDB()
	})

	return httptest.NewServer(newServerMux())
}

func doJSONRequest(t *testing.T, client *http.Client, method, url string, body any, token string) *http.Response {
	t.Helper()

	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewBuffer(payload)
	}

	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

func readJSONMap(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	defer resp.Body.Close()

	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return out
}

func TestAuthFlowAndProtectedUsers(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	client := srv.Client()

	registerResp := doJSONRequest(t, client, http.MethodPost, srv.URL+"/register", map[string]string{
		"username": "tester",
		"email":    "tester@example.com",
		"password": "secret123",
	}, "")
	if registerResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected register 201, got %d", registerResp.StatusCode)
	}
	registerBody := readJSONMap(t, registerResp)
	if registerBody["token"] == nil {
		t.Fatalf("register should return token")
	}

	unauthorizedResp := doJSONRequest(t, client, http.MethodGet, srv.URL+"/users", nil, "")
	if unauthorizedResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected users without token 401, got %d", unauthorizedResp.StatusCode)
	}
	_ = unauthorizedResp.Body.Close()

	loginResp := doJSONRequest(t, client, http.MethodPost, srv.URL+"/login", map[string]string{
		"identifier": "tester",
		"password":   "secret123",
	}, "")
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("expected login 200, got %d", loginResp.StatusCode)
	}
	loginBody := readJSONMap(t, loginResp)
	token, ok := loginBody["token"].(string)
	if !ok || token == "" {
		t.Fatalf("login should return token")
	}

	usersResp := doJSONRequest(t, client, http.MethodGet, srv.URL+"/users", nil, token)
	if usersResp.StatusCode != http.StatusOK {
		t.Fatalf("expected users with token 200, got %d", usersResp.StatusCode)
	}
	defer usersResp.Body.Close()

	var users []map[string]any
	if err := json.NewDecoder(usersResp.Body).Decode(&users); err != nil {
		t.Fatalf("decode users list: %v", err)
	}
	if len(users) == 0 {
		t.Fatalf("expected at least one user in list")
	}
}

func TestRoomAndMessageFlow(t *testing.T) {
	srv := setupTestServer(t)
	defer srv.Close()

	client := srv.Client()

	registerResp := doJSONRequest(t, client, http.MethodPost, srv.URL+"/register", map[string]string{
		"username": "roomuser",
		"email":    "roomuser@example.com",
		"password": "secret123",
	}, "")
	registerBody := readJSONMap(t, registerResp)
	token, ok := registerBody["token"].(string)
	if !ok || token == "" {
		t.Fatalf("register should return token")
	}

	createRoomResp := doJSONRequest(t, client, http.MethodPost, srv.URL+"/rooms", map[string]string{
		"name": "music",
	}, token)
	if createRoomResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected create room 201, got %d", createRoomResp.StatusCode)
	}
	createRoomBody := readJSONMap(t, createRoomResp)
	roomObj, ok := createRoomBody["room"].(map[string]any)
	if !ok {
		t.Fatalf("room object not found")
	}

	roomIDFloat, ok := roomObj["id"].(float64)
	if !ok {
		t.Fatalf("room id missing or invalid")
	}
	roomID := int(roomIDFloat)

	postMsgResp := doJSONRequest(t, client, http.MethodPost, srv.URL+"/rooms/messages", map[string]any{
		"room_id": roomID,
		"content": "hello room",
	}, token)
	if postMsgResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected post message 201, got %d", postMsgResp.StatusCode)
	}
	_ = postMsgResp.Body.Close()

	msgResp := doJSONRequest(t, client, http.MethodGet, srv.URL+"/rooms/messages?room_id=3", nil, token)
	if msgResp.StatusCode != http.StatusOK {
		t.Fatalf("expected get messages 200, got %d", msgResp.StatusCode)
	}
	msgBody := readJSONMap(t, msgResp)
	msgs, ok := msgBody["messages"].([]any)
	if !ok || len(msgs) == 0 {
		t.Fatalf("expected at least one message")
	}
}

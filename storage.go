package main

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type Room struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID        int       `json:"id"`
	RoomID    int       `json:"room_id"`
	UserID    int       `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

var db *sql.DB

func InitDB(path string) error {
	database, err := sql.Open("sqlite", path)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}

	if _, err = database.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		database.Close()
		return fmt.Errorf("enable foreign keys: %w", err)
	}

	if err = createSchema(database); err != nil {
		database.Close()
		return err
	}

	if err = seedDefaultData(database); err != nil {
		database.Close()
		return err
	}

	db = database
	return nil
}

func CloseDB() {
	if db != nil {
		_ = db.Close()
		db = nil
	}
}

func DBPing() error {
	if db == nil {
		return errors.New("database is not initialized")
	}
	return db.Ping()
}

func createSchema(database *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS rooms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    content TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY(room_id) REFERENCES rooms(id) ON DELETE CASCADE,
    FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
);
`

	if _, err := database.Exec(schema); err != nil {
		return fmt.Errorf("create schema: %w", err)
	}
	return nil
}

func seedDefaultData(database *sql.DB) error {
	_, err := database.Exec(`
INSERT OR IGNORE INTO rooms(name) VALUES (?), (?);
`, "general", "tech")
	if err != nil {
		return fmt.Errorf("seed rooms: %w", err)
	}
	return nil
}

func CreateUser(username, email, password string) (User, error) {
	if db == nil {
		return User{}, errors.New("database is not initialized")
	}

	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))
	if username == "" || email == "" || password == "" {
		return User{}, errors.New("username, email and password are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	result, err := db.Exec(`
INSERT INTO users(username, email, password_hash)
VALUES (?, ?, ?)
`, username, email, string(hash))
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return User{}, errors.New("username or email already exists")
		}
		return User{}, fmt.Errorf("create user: %w", err)
	}

	id64, err := result.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("get new user id: %w", err)
	}

	return User{ID: int(id64), Username: username, Email: email}, nil
}

func AuthenticateUser(identifier, password string) (User, error) {
	if db == nil {
		return User{}, errors.New("database is not initialized")
	}

	identifier = strings.TrimSpace(identifier)
	if identifier == "" || password == "" {
		return User{}, errors.New("identifier and password are required")
	}

	var user User
	var passwordHash string
	err := db.QueryRow(`
SELECT id, username, email, password_hash
FROM users
WHERE username = ? OR email = ?
LIMIT 1
`, identifier, strings.ToLower(identifier)).Scan(&user.ID, &user.Username, &user.Email, &passwordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, errors.New("invalid credentials")
		}
		return User{}, fmt.Errorf("authenticate user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)); err != nil {
		return User{}, errors.New("invalid credentials")
	}

	return user, nil
}

func GetAllUsers() ([]User, error) {
	if db == nil {
		return nil, errors.New("database is not initialized")
	}

	rows, err := db.Query(`SELECT id, username, email FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func GetAllRooms() ([]Room, error) {
	if db == nil {
		return nil, errors.New("database is not initialized")
	}

	rows, err := db.Query(`SELECT id, name, created_at FROM rooms ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]Room, 0)
	for rows.Next() {
		var room Room
		if err := rows.Scan(&room.ID, &room.Name, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return rooms, nil
}

func AddRoom(name string) (Room, error) {
	if db == nil {
		return Room{}, errors.New("database is not initialized")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return Room{}, errors.New("name is required")
	}

	result, err := db.Exec(`INSERT INTO rooms(name) VALUES (?)`, name)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Room{}, errors.New("room already exists")
		}
		return Room{}, fmt.Errorf("create room: %w", err)
	}

	id64, err := result.LastInsertId()
	if err != nil {
		return Room{}, fmt.Errorf("get room id: %w", err)
	}

	var room Room
	err = db.QueryRow(`SELECT id, name, created_at FROM rooms WHERE id = ?`, id64).Scan(&room.ID, &room.Name, &room.CreatedAt)
	if err != nil {
		return Room{}, fmt.Errorf("fetch created room: %w", err)
	}

	return room, nil
}

func GetMessagesByRoomID(roomID int) ([]Message, error) {
	if db == nil {
		return nil, errors.New("database is not initialized")
	}

	var exists int
	err := db.QueryRow(`SELECT COUNT(1) FROM rooms WHERE id = ?`, roomID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("check room existence: %w", err)
	}
	if exists == 0 {
		return nil, errors.New("room not found")
	}

	rows, err := db.Query(`
SELECT id, room_id, user_id, content, created_at
FROM messages
WHERE room_id = ?
ORDER BY id ASC
`, roomID)
	if err != nil {
		return nil, fmt.Errorf("query messages: %w", err)
	}
	defer rows.Close()

	messages := make([]Message, 0)
	for rows.Next() {
		var message Message
		if err := rows.Scan(&message.ID, &message.RoomID, &message.UserID, &message.Content, &message.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, message)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}

	return messages, nil
}

func AddMessage(roomID, userID int, content string) (Message, error) {
	if db == nil {
		return Message{}, errors.New("database is not initialized")
	}

	content = strings.TrimSpace(content)
	if roomID <= 0 || userID <= 0 || content == "" {
		return Message{}, errors.New("room_id, user_id and content are required")
	}

	result, err := db.Exec(`
INSERT INTO messages(room_id, user_id, content)
VALUES (?, ?, ?)
`, roomID, userID, content)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			return Message{}, errors.New("room or user does not exist")
		}
		return Message{}, fmt.Errorf("create message: %w", err)
	}

	id64, err := result.LastInsertId()
	if err != nil {
		return Message{}, fmt.Errorf("get message id: %w", err)
	}

	var message Message
	err = db.QueryRow(`
SELECT id, room_id, user_id, content, created_at
FROM messages
WHERE id = ?
`, id64).Scan(&message.ID, &message.RoomID, &message.UserID, &message.Content, &message.CreatedAt)
	if err != nil {
		return Message{}, fmt.Errorf("fetch message: %w", err)
	}

	return message, nil
}

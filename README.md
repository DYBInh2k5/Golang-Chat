# Golang Chat API (SQLite + JWT)

Project backend Golang co:
- SQLite database that
- JWT authentication + middleware
- API cho users, rooms, messages
- Upload file vao thu muc `uploads`
- Test tich hop voi `httptest`

## Yeu cau

- Go 1.22+

## Cau hinh moi truong

Tham khao file `.env.example`:

- `PORT` (mac dinh: `8080`)
- `DB_PATH` (mac dinh: `app.db`)
- `JWT_SECRET` (mac dinh dev: `dev-secret-change-me`)

## Chay du an

```bash
go mod tidy
go run .
```

Server mac dinh chay tai `http://localhost:8080`.

## API

Public:
- `GET /health`
- `POST /register`
- `POST /login`

Protected (can header `Authorization: Bearer <token>`):
- `GET /users`
- `GET /rooms`
- `POST /rooms`
- `GET /rooms/messages?room_id=1`
- `POST /rooms/messages`
- `POST /upload` (multipart form field: `file`)

## Vi du nhanh

Dang ky:

```bash
curl -X POST http://localhost:8080/register \
	-H "Content-Type: application/json" \
	-d '{"username":"alice","email":"alice@example.com","password":"secret123"}'
```

Dang nhap:

```bash
curl -X POST http://localhost:8080/login \
	-H "Content-Type: application/json" \
	-d '{"identifier":"alice","password":"secret123"}'
```

Tao room (thay TOKEN):

```bash
curl -X POST http://localhost:8080/rooms \
	-H "Authorization: Bearer TOKEN" \
	-H "Content-Type: application/json" \
	-d '{"name":"music"}'
```

## Chay test

```bash
go test ./...
```

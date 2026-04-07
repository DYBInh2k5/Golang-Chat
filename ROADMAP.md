# Roadmap Phat Trien Du An Go Chat API

## Muc tieu

Xay dung backend chat API on dinh, bao mat, de mo rong va san sang deploy.

## Giai doan 1 - Nen tang hoan chinh (Done)

- [x] HTTP server voi route co ban
- [x] SQLite database (users, rooms, messages)
- [x] Dang ky, dang nhap, hash password
- [x] JWT auth + middleware
- [x] API rooms/messages co bao ve token
- [x] Upload file co ban
- [x] Integration test voi httptest

## Giai doan 2 - Chuan hoa kien truc

- [ ] Tach layer theo huong clean architecture:
  - [ ] handler
  - [ ] service
  - [ ] repository
  - [ ] model
- [ ] Tach package theo thu muc:
  - [ ] cmd/api
  - [ ] internal/config
  - [ ] internal/auth
  - [ ] internal/http
  - [ ] internal/store
- [ ] Bo sung quan ly config .env
- [ ] Them migration tool (goose hoac migrate)

## Giai doan 3 - Bao mat va xac thuc nang cao

- [ ] Refresh token + revoke token
- [ ] Role-based access control (user, admin)
- [ ] Rate limiting login
- [ ] Validate input chat che (email, password, payload size)
- [ ] Gioi han loai file upload + scan MIME

## Giai doan 4 - Chat realtime

- [ ] Them WebSocket endpoint
- [ ] Quan ly room subscription
- [ ] Broadcast message realtime
- [ ] Presence (online/offline)
- [ ] Typing indicator

## Giai doan 5 - Chat luong va test

- [ ] Unit test cho service/repository
- [ ] Tang test coverage >= 80%
- [ ] Add benchmark cho endpoint quan trong
- [ ] Add lint va static analysis:
  - [ ] golangci-lint
  - [ ] go vet
  - [ ] staticcheck

## Giai doan 6 - Van hanh va deploy

- [ ] Dockerfile toi uu image nho
- [ ] Docker Compose cho local stack
- [ ] Structured logging (JSON)
- [ ] Metrics + health + readiness
- [ ] CI/CD (GitHub Actions):
  - [ ] test
  - [ ] build
  - [ ] security scan
  - [ ] release artifact

## Giai doan 7 - Mo rong san pham

- [ ] Search message
- [ ] Message reactions
- [ ] Edit/Delete message
- [ ] Direct message 1-1
- [ ] Notification service

## Uu tien de xuat (2 tuan)

### Tuan 1

- Refactor kien truc (Giai doan 2)
- Add migration + config env
- Chuan hoa error response

### Tuan 2

- Refresh token + role (Giai doan 3)
- Unit test cho service/repository
- Setup CI can ban

## Dinh nghia hoan thanh (Definition of Done)

Mot task duoc xem la hoan thanh khi:

- Co test pass
- Co cap nhat tai lieu lien quan
- Khong lam vo API cu (hoac co migration note)
- Da duoc review code

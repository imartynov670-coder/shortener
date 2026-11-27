# URL Shortener

Учебный сервис сокращения URL на Go. Данные хранятся in-memory, пользователь
определяется по подписанной HMAC-SHA256 cookie.

## Запуск

```bash
go run ./cmd/shortener
# Auto Message Sender (Golang + PostgreSQL) for insider

This project automatically sends 2 unsent messages from the database every 2 minutes using a custom Go ticker (no cron). Sent messages are tracked and not resent.
Bonus: Message IDs are cached in Redis.

## Tech Stack

- Golang
- PostgreSQL
- Redis (optional)
- Gin (API)
- Docker + Docker Compose
- Swagger

## How to Run in IDE
```bash
# Navigate to project directory and execute:
go run cmd/main.go -config config/server-dev.yaml
```
## How to Run (Docker)

```bash
# Clone the repo
git clone https://github.com/yogesh18888/auto-message-sender-insider-project.git
cd auto-message-sender-insider-project

# Run the app + PostgreSQL
docker compose build
docker compose up -d
```

## Swagger URL

```bash
http://localhost:8080/swagger/index.html
```
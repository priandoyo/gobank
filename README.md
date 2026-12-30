# GoBank – Banking API with Go

A simple banking backend built using Golang. This project demonstrates REST API development, money transfers, transaction history, Go compilation, and Docker containerization.

## Initial Bank Accounts

| Account ID | Name | Initial Balance |
|---|---|---:|
| 001 | Adi | Rp10,000,000 |
| 002 | Budi | Rp5,000,000 |
| 003 | Citra | Rp7,000,000 |
| | **Total** | **Rp22,000,000** |

## API Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/accounts` | List all accounts |
| GET | `/balance?id=001` | Check account balance |
| POST | `/transfer` | Transfer money |
| GET | `/transactions` | View transaction history |

## Technology Stack

- Go (Golang)
- Go net/http
- JSON
- curl
- Docker
- Google Cloud Shell
- GitHub

No external Go frameworks or dependencies are required.

## 1. Run the Application

```bash
go run .
```

Server runs on port 8080.

## 2. Test the APIs

List accounts:

```bash
curl localhost:8080/accounts
```

Check balance:

```bash
curl "localhost:8080/balance?id=001"
```

Transfer Rp2 million from Adi to Budi:

```bash
curl -X POST localhost:8080/transfer \
-H "Content-Type: application/json" \
-d '{"from":"001","to":"002","amount":2000000}'
```

Transfer Rp1 million from Budi to Citra:

```bash
curl -X POST localhost:8080/transfer \
-H "Content-Type: application/json" \
-d '{"from":"002","to":"003","amount":1000000}'
```

View transactions:

```bash
curl localhost:8080/transactions
```

## 3. Compile Go

```bash
go build -o gobank .
```

Run the executable:

```bash
./gobank
```

## 4. Docker Deployment

Build:

```bash
docker build -t gobank .
```

Run:

```bash
docker run -d \
--name gobank \
-p 8080:8080 \
gobank
```

Check:

```bash
docker ps
docker logs gobank
```

Stop:

```bash
docker stop gobank
docker rm gobank
```

## 5. Expected Final Balances

After the two example transfers:

| Account | Final Balance |
|---|---:|
| Adi | Rp8,000,000 |
| Budi | Rp6,000,000 |
| Citra | Rp8,000,000 |
| **Total** | **Rp22,000,000** |

## 6. Project Structure

```text
gobank/
├── main.go
├── go.mod
├── Dockerfile
└── README.md
```

## 7. Architecture

```text
API Client
    |
    v
Go HTTP Server :8080
    |
    +-- /accounts
    +-- /balance
    +-- /transfer
    +-- /transactions
    |
    v
In-Memory Banking Data
```

## 8. Learning Objectives

1. Go programming.
2. REST API development.
3. JSON request and response handling.
4. Banking business logic.
5. Concurrent access protection using mutexes.
6. Go compilation.
7. Docker multi-stage builds.
8. Container deployment.

## 9. Limitations

GoBank is an educational prototype. It uses in-memory storage, has no authentication, and is not suitable for real financial transactions.

Future improvements include PostgreSQL, authentication, persistent audit logs, automated testing, and Kubernetes deployment.

**Repository:** https://github.com/priandoyo/gobank

**Purpose:** Educational software engineering and infrastructure experiment.

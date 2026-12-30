# GoBank — A Mini Banking REST API Built with Go

![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Multi--stage-2496ED?logo=docker&logoColor=white)
![Status](https://img.shields.io/badge/Project-Educational-blue)

GoBank is a miniature banking backend developed using **Golang (Go)**. It demonstrates how to build a REST API, manage simple banking transactions, compile an application into a standalone executable, and package it into a lightweight Docker image.

The project was developed and tested in Google Cloud Shell.

The purpose is not to build a production banking system. It is to explore the relationship between programming languages, HTTP servers, API routing, compilation, and containerization through a practical example.

---

## 1. Project Background

A simple banking application is a useful way to explore backend engineering concepts.

Rather than introducing a large framework, GoBank uses the Go standard library to implement its HTTP server and REST API.

The application starts with three bank accounts:

| Account ID | Customer | Initial Balance |
|---|---|---:|
| 001 | Adi | Rp10,000,000 |
| 002 | Budi | Rp5,000,000 |
| 003 | Citra | Rp7,000,000 |
| | **Total** | **Rp22,000,000** |

The application supports account inquiries, balance checks, money transfers, and transaction history.

All banking data is stored in memory.

---

## 2. API Endpoints

GoBank provides four REST API endpoints.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/accounts` | List all bank accounts |
| GET | `/balance?id=001` | Check an account balance |
| POST | `/transfer` | Transfer money between accounts |
| GET | `/transactions` | Retrieve transaction history |

### Example API requests

List all accounts:

```bash
curl localhost:8080/accounts
```

Check Adi's balance:

```bash
curl "localhost:8080/balance?id=001"
```

Transfer Rp2 million from Adi to Budi:

```bash
curl -X POST localhost:8080/transfer \
-H "Content-Type: application/json" \
-d '{"from":"001","to":"002","amount":2000000}'
```

Retrieve transaction history:

```bash
curl localhost:8080/transactions
```

---

## 3. Architecture

The application uses one Go HTTP server listening on port 8080.

```text
                   API CLIENT
                       |
                       |
                       v
              Go HTTP Server
                Port 8080
                       |
                       |
                 HTTP ServeMux
                       |
          +------------+------------+
          |            |            |
          v            v            v
       /accounts    /balance     /transfer
          |            |            |
          |            |            |
          +------------+------------+
                       |
                       v
                Banking Logic
                       |
                       v
                In-Memory Data
                       |
                       v
                 /transactions
```

The actual routing is implemented using Go's standard library:

```go
mux := http.NewServeMux()

mux.HandleFunc("/accounts", accountsHandler)
mux.HandleFunc("/balance", balanceHandler)
mux.HandleFunc("/transfer", transferHandler)
mux.HandleFunc("/transactions", transactionsHandler)

http.ListenAndServe(":8080", mux)
```

The `ServeMux` component matches incoming HTTP requests to the appropriate handler.

This is an important architectural observation: **one HTTP server can expose multiple API endpoints without requiring Nginx.**

---

## 4. Lessons Learned

### Lesson 1 — Multiple APIs do not necessarily require Nginx

One interesting discovery from this experiment is that Go can serve multiple API endpoints directly.

In many traditional web architectures, Nginx is introduced as a reverse proxy in front of application servers.

However, Go's standard library already includes an HTTP server and request multiplexer.

For this project:

- One Go process runs the HTTP server.
- One TCP port, 8080, accepts incoming requests.
- `http.ServeMux` routes requests to the correct handler.
- Each endpoint has its own handler function.

For example:

```text
Request: GET /accounts
             |
             v
         ServeMux
             |
             v
       accountsHandler
```

Another request:

```text
Request: POST /transfer
             |
             v
         ServeMux
             |
             v
       transferHandler
```

There is no requirement to install Nginx just to support these four endpoints.

**Important distinction:** Nginx is still useful for other purposes, including TLS termination, reverse proxying, load balancing, caching, and routing across multiple backend services.

The lesson is not that Nginx is unnecessary in every architecture. It is that an application can provide HTTP routing itself.

### Lesson 2 — Go is compiled into a native executable

Unlike interpreted execution models, Go normally compiles source code into machine code before execution.

The compilation command is:

```bash
go build -o gobank .
```

This produces a standalone executable:

```bash
./gobank
```

The experiment produced the following result in Google Cloud Shell:

```text
-rwxrwxr-x 1 anjar_priandoyo anjar_priandoyo 9.5M gobank
```

The executable was approximately **9.5 MB**.

This means the application can run without requiring the Go compiler or Go development environment to be installed on the destination machine.

The Go compiler is used during the build process, not every time the application starts.

Potential advantages include:

- Native machine-code execution.
- Fast application startup.
- Convenient application distribution.
- No separate language runtime installation for a typical standalone Go executable.

Go is particularly interesting for backend services, infrastructure tools, networking applications, and cloud-native software.

### Lesson 3 — Docker can package a compiled Go application into a small image

GoBank uses a multi-stage Docker build.

The first stage compiles the Go application:

```dockerfile
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o gobank .
```

The second stage packages the executable into a smaller runtime image:

```dockerfile
FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/gobank .

EXPOSE 8080

CMD ["./gobank"]
```

The important concept is that the final image does not need to contain the Go compiler or the complete Go development environment.

It only needs the compiled application and its required runtime environment.

The actual Docker build reported:

```text
IMAGE           DISK USAGE   CONTENT SIZE
gobank:latest   24.5MB       8.14MB
```

This demonstrates how a multi-stage build can reduce the final deployment image.

The Docker image is not itself a compiled program. Docker packages the compiled binary together with the runtime filesystem and configuration.

### Lesson 4 — Application size and Docker image size are different

The experiment produced two different measurements:

| Component | Observed size |
|---|---:|
| Compiled Go executable | 9.5 MB |
| Docker image disk usage | 24.5 MB |
| Docker image content size | 8.14 MB |

These figures are different because they measure different things.

The standalone executable contains the compiled Go application.

The Docker image contains the executable plus the Alpine Linux runtime filesystem and image metadata/layers.

Docker's disk usage and content size are also different measurements. They should not be treated as interchangeable.

### Lesson 5 — Docker does not replace the application

The application works before Docker is introduced.

It can be started directly:

```bash
go run .
```

Or using its compiled executable:

```bash
./gobank
```

Docker provides another way to package and run the same application:

```bash
docker run -d -p 8080:8080 gobank
```

This separation is important:

- Go develops and builds the application.
- The HTTP server handles incoming API requests.
- Docker packages the application and its environment.
- Infrastructure platforms can deploy and manage the container.

---

## 5. Development Environment

The project was developed using Google Cloud Shell.

Environment observed during the experiment:

| Component | Version / Environment |
|---|---|
| Operating system | Ubuntu 24.04 (Noble) |
| Go | go1.27.5 linux/amd64 |
| Git | 2.43.0 |
| Docker | Google Cloud Shell Docker environment |
| Editor | nano |
| Terminal file viewer | bat / batcat |
| Repository | GitHub |

The module declares Go 1.23:

```go
module gobank

go 1.23
```

The Cloud Shell environment used a newer Go installation.

---

## 6. Installation and Execution

Clone the repository:

```bash
git clone https://github.com/priandoyo/gobank.git
```

Enter the project directory:

```bash
cd gobank
```

Check the source files:

```bash
ls -al
```

Expected structure:

```text
gobank/
├── Dockerfile
├── go.mod
├── main.go
└── README.md
```

Prepare the Go module:

```bash
go mod tidy
```

Format the source:

```bash
gofmt -w main.go
```

Run the application:

```bash
go run .
```

The server starts on port 8080.

---

## 7. Testing the Banking APIs

### Initial account balances

```bash
curl localhost:8080/accounts
```

Expected response:

```json
[
  {
    "id": "001",
    "name": "Adi",
    "balance": 10000000
  },
  {
    "id": "002",
    "name": "Budi",
    "balance": 5000000
  },
  {
    "id": "003",
    "name": "Citra",
    "balance": 7000000
  }
]
```

### Check individual balance

```bash
curl "localhost:8080/balance?id=001"
```

### Execute a transfer

```bash
curl -X POST localhost:8080/transfer \
-H "Content-Type: application/json" \
-d '{"from":"001","to":"002","amount":2000000}'
```

Example response:

```json
{
  "message": "Transfer successful",
  "transaction": {
    "id": 1,
    "from": "001",
    "to": "002",
    "amount": 2000000
  }
}
```

### Check the updated accounts

```bash
curl localhost:8080/accounts
```

After transferring Rp2 million from Adi to Budi:

| Account | Initial Balance | Final Balance |
|---|---:|---:|
| Adi | Rp10,000,000 | Rp8,000,000 |
| Budi | Rp5,000,000 | Rp7,000,000 |
| Citra | Rp7,000,000 | Rp7,000,000 |
| **Total** | **Rp22,000,000** | **Rp22,000,000** |

The total balance remains Rp22 million.

---

## 8. Compiling the Application

Compile the application:

```bash
go build -o gobank .
```

Inspect the executable:

```bash
ls -lh gobank
```

Run it:

```bash
./gobank
```

The application can now run independently of the Go compiler.

To inspect the executable type:

```bash
file gobank
```

To inspect its dependencies:

```bash
ldd gobank
```

For a statically linked executable, `ldd` may report that it is not a dynamic executable.

---

## 9. Docker Deployment

Build the image:

```bash
docker build -t gobank .
```

List Docker images:

```bash
docker images
```

Start the container:

```bash
docker run -d \
--name gobank \
-p 8080:8080 \
gobank
```

Check the running container:

```bash
docker ps
```

Check application logs:

```bash
docker logs gobank
```

Test the API:

```bash
curl localhost:8080/accounts
```

Stop the container:

```bash
docker stop gobank
```

Remove the container:

```bash
docker rm gobank
```

Remove the image if no longer required:

```bash
docker rmi gobank
```

---

## 10. Understanding the Technology Stack

| Technology | Responsibility |
|---|---|
| Go | Programming language |
| `net/http` | HTTP server and request handling |
| `http.ServeMux` | API request routing |
| JSON | API request and response format |
| `sync.Mutex` | Protect shared in-memory data from concurrent access |
| `go build` | Compile the Go application |
| Docker | Package and run the application in a container |
| Alpine Linux | Lightweight container base image |
| Git | Version control |
| GitHub | Source code repository |
| Google Cloud Shell | Development and testing environment |

No external Go framework or third-party Go dependency is required for the application.

---

## 11. Important Limitations

GoBank is an educational prototype, not a production banking application.

Current limitations:

1. **In-memory storage:** Data disappears when the application restarts.
2. **No authentication:** API endpoints are publicly accessible to anyone who can reach the server.
3. **No database:** There is no persistent storage or database transaction management.
4. **Money representation:** The example uses `float64`. Production banking systems should use integer minor units or an appropriate decimal representation.
5. **Single application instance:** The mutex protects shared state inside one process, but does not provide distributed transaction consistency across multiple instances.
6. **No production security controls:** TLS, authorization, rate limiting, audit logging, and comprehensive input validation would need to be implemented.

The application is intended to demonstrate backend concepts rather than handle real financial transactions.

---

## 12. Future Improvements

Possible development stages:

| Version | Improvement |
|---|---|
| V1 | Basic Go banking REST API |
| V2 | Database integration using PostgreSQL |
| V3 | Authentication and authorization |
| V4 | API documentation using OpenAPI |
| V5 | Unit and integration testing |
| V6 | Logging, monitoring, and observability |
| V7 | Kubernetes deployment |
| V8 | API gateway and reverse proxy integration |

A future version could introduce Nginx or an API gateway to explore how multiple backend services can be exposed through a common entry point.

---

## 13. References and Further Reading

### Go programming and HTTP

1. [The Go Programming Language](https://go.dev/)
   - Official Go language website.

2. [A Tour of Go](https://go.dev/tour/)
   - Interactive introduction to Go syntax and programming concepts.

3. [Go net/http Package](https://pkg.go.dev/net/http)
   - Official documentation for HTTP clients, servers, handlers, and routing.

4. [Go Command Documentation](https://pkg.go.dev/cmd/go)
   - Documentation for commands such as `go run`, `go build`, and `go test`.

5. [Go FAQ](https://go.dev/doc/faq)
   - Background on Go design decisions, compilation, concurrency, and language characteristics.

### Docker and containers

6. [Docker Documentation](https://docs.docker.com/)
   - Official Docker documentation.

7. [Docker Multi-stage Builds](https://docs.docker.com/build/building/multi-stage/)
   - Explanation of how to separate build environments from final runtime images.

8. [Docker Image Documentation](https://docs.docker.com/get-started/docker-concepts/building-images/)
   - Background on Docker images and image construction.

### HTTP and reverse proxy

9. [Nginx Documentation](https://nginx.org/en/docs/)
   - Reverse proxy, web server, and load balancing concepts.

10. [MDN HTTP Overview](https://developer.mozilla.org/en-US/docs/Web/HTTP)
    - HTTP methods, requests, responses, and protocol fundamentals.

---

## 14. Final Observations

This small experiment demonstrates several important backend engineering concepts.

- A single Go HTTP server can expose multiple API endpoints without requiring Nginx.
- Go compiles into a standalone native executable.
- The compiled executable in this experiment was approximately 9.5 MB.
- Docker multi-stage builds can produce relatively small runtime images.
- The Docker image reported 24.5 MB disk usage and 8.14 MB content size.
- An application can be developed, compiled, tested, and containerized directly in Google Cloud Shell.

The most important lesson is that **application development, HTTP serving, compilation, and containerization are separate concepts that work together.**

GoBank is a practical starting point for exploring these concepts before moving toward databases, API gateways, distributed services, and Kubernetes.

---

**Repository:** https://github.com/priandoyo/gobank

**Project:** GoBank — Mini Banking REST API

**Purpose:** Educational software engineering, backend development, and cloud infrastructure experiment.

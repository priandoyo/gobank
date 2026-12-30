package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// Account represents a bank account.
type Account struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

// Transaction represents a money transfer.
type Transaction struct {
	ID     int       `json:"id"`
	From   string    `json:"from"`
	To     string    `json:"to"`
	Amount float64   `json:"amount"`
	Time   time.Time `json:"time"`
}

// TransferRequest represents an API transfer request.
type TransferRequest struct {
	From   string  `json:"from"`
	To     string  `json:"to"`
	Amount float64 `json:"amount"`
}

var mu sync.Mutex

// Initial bank accounts.
var accounts = map[string]*Account{
	"001": {ID: "001", Name: "Adi", Balance: 10000000},
	"002": {ID: "002", Name: "Budi", Balance: 5000000},
	"003": {ID: "003", Name: "Citra", Balance: 7000000},
}

var transactions []Transaction
var nextID = 1

// JSON response helper.
func respond(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// API 1: List all accounts.
func accountsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	result := make([]Account, 0, len(accounts))

	for _, account := range accounts {
		result = append(result, *account)
	}

	respond(w, 200, result)
}

// API 2: Check account balance.
func balanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}

	id := r.URL.Query().Get("id")

	mu.Lock()
	defer mu.Unlock()

	account, exists := accounts[id]

	if !exists {
		http.Error(w, "Account not found", 404)
		return
	}

	respond(w, 200, account)
}

// API 3: Transfer money.
func transferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}

	var req TransferRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", 400)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Amount must be positive", 400)
		return
	}

	if req.Amount != float64(int64(req.Amount)) {
		http.Error(w, "Amount must be a whole number", 400)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	from, fromOK := accounts[req.From]
	to, toOK := accounts[req.To]

	if !fromOK || !toOK {
		http.Error(w, "Account not found", 404)
		return
	}

	if req.From == req.To {
		http.Error(w, "Cannot transfer to same account", 400)
		return
	}

	if from.Balance < req.Amount {
		http.Error(w, "Insufficient balance", 400)
		return
	}

	// Execute transfer.
	from.Balance -= req.Amount
	to.Balance += req.Amount

	// Record transaction.
	tx := Transaction{
		ID:     nextID,
		From:   req.From,
		To:     req.To,
		Amount: req.Amount,
		Time:   time.Now().UTC(),
	}

	nextID++
	transactions = append(transactions, tx)

	respond(w, 200, map[string]interface{}{
		"message":     "Transfer successful",
		"transaction": tx,
	})
}

// API 4: Transaction history.
func transactionsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	result := make([]Transaction, len(transactions))
	copy(result, transactions)

	respond(w, 200, result)
}

// Main application.
func main() {

	mux := http.NewServeMux()

	mux.HandleFunc("/accounts", accountsHandler)
	mux.HandleFunc("/balance", balanceHandler)
	mux.HandleFunc("/transfer", transferHandler)
	mux.HandleFunc("/transactions", transactionsHandler)

	fmt.Println("================================")
	fmt.Println("        GoBank API Server")
	fmt.Println("================================")
	fmt.Println("Server running on port 8080")
	fmt.Println()
	fmt.Println("GET  /accounts")
	fmt.Println("GET  /balance?id=001")
	fmt.Println("POST /transfer")
	fmt.Println("GET  /transactions")
	fmt.Println("================================")

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		fmt.Println("Server error:", err)
	}
}

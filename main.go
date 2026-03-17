package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	// Import the MySQL/MariaDB driver
	_ "github.com/go-sql-driver/mysql"
)

// Global database connection pool
var db *sql.DB

func main() {
	// 1. Initialize Database Connection
	initDB()
	defer db.Close()

	// 2. Set up HTTP Routes
	// Note: We use the /api/ prefix to match the Firebase Hosting rewrite rule
	http.HandleFunc("/api/health", healthCheckHandler)
	http.HandleFunc("/api/users", usersHandler)

	// 3. Start the Server
	// Cloud Run injects the PORT environment variable (default is 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func initDB() {
	var err error

	// Read connection variables from Environment
	dbUser := os.Getenv("DB_USER")
	dbPwd := os.Getenv("DB_PASS")
	dbName := os.Getenv("DB_NAME")
	instanceConnName := os.Getenv("INSTANCE_CONNECTION_NAME") // Format: project:region:instance

	// Cloud Run mounts Cloud SQL sockets in the /cloudsql directory
	socketDir := os.Getenv("DB_SOCKET_DIR")
	if socketDir == "" {
		socketDir = "/cloudsql"
	}

	// Construct the Data Source Name (DSN) for Unix Sockets
	// Format: user:password@unix(/cloudsql/project:region:instance)/dbname
	dsn := fmt.Sprintf("%s:%s@unix(%s/%s)/%s?parseTime=true",
		dbUser, dbPwd, socketDir, instanceConnName, dbName)

	// If developing locally, you might want to use a TCP connection instead:
	// dsn = fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?parseTime=true", dbUser, dbPwd, dbName)

	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}

	// ==========================================
	// CRITICAL: Connection Pooling for Cloud Run
	// ==========================================
	// Cloud Run scales from 0 to N instances. If N goes up to 100,
	// and each instance opens 100 connections, MariaDB will crash.
	// We strictly limit connections PER INSTANCE here.
	db.SetMaxOpenConns(5)                  // Max active connections per instance
	db.SetMaxIdleConns(2)                  // Max idle connections to keep alive
	db.SetConnMaxLifetime(15 * time.Minute) // Recycle connections every 15 mins

	// Verify connection is valid
	if err = db.Ping(); err != nil {
		log.Fatalf("Database ping failed: %v", err)
	}
	log.Println("Successfully connected to MariaDB!")
}

// --- Handlers ---

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	// Simple query to verify DB is responding
	var result string
	err := db.QueryRow("SELECT 'API and DB are healthy!'").Scan(&result)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok", "message": result})
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
	// Example of standard JSON response (replace with actual MariaDB query)
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode([]map[string]string{
			{"id": "1", "name": "Alice"},
			{"id": "2", "name": "Bob"},
		})
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

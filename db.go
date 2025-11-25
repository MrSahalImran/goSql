package main

import (
    "database/sql"
    "fmt"
    "log"

    // PostgreSQL Driver
    _ "github.com/lib/pq"
)

// DB is the connection pool used by SQLBoiler as its Executor
var DB *sql.DB 

// NOTE: You should load credentials from environment variables 
// in a real application, but we hardcode them here for simplicity.
const (
    dbHost     = "localhost"
    dbPort     = 5432
    dbUser     = "sqlUser"      // Matches your Docker setup
    dbPassword = "password"     // Matches your Docker setup
    dbName     = "sqldata"      // Matches your Docker setup
)

func InitializeDB() { 
    var err error
    
    // Construct the connection string (DSN)
    connStr := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
        dbHost, dbPort, dbUser, dbPassword, dbName)

    // Connect using the standard sql.Open
    DB, err = sql.Open("postgres", connStr)
    if err != nil {
        log.Fatalf("Failed to open database: %v", err)
    }

    if err := DB.Ping(); err != nil {
        log.Fatalf("Failed to connect to the database: %v", err)
    }

    // --- REMOVED SCHEMA SETUP ---
    // The manual CREATE TABLE commands for Users and Books are removed.
    // In a production Go/PostgreSQL app, schema management is done 
    // using migration tools (e.g., Goose, Migrate) or SQLBoiler's generation.
    // We already ran the SQL commands manually, so the tables exist.
    
    log.Println("PostgreSQL connection successful. DB Executor is ready.")
}
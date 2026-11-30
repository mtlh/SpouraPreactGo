package db

import (
	"database/sql"
	"log"
	"os"
	"sync"
	"time"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

var (
	once sync.Once
	pool *sql.DB
)

// InitDB returns the process-wide connection pool.
//
// It used to call sql.Open on every request and the handlers closed it again, so each
// request paid for a fresh connection (including the TLS handshake to Turso) and no
// connection was ever reused between invocations of a warm function.
func InitDB() *sql.DB {
	once.Do(func() {
		// Construct connection string from environment variables
		url := os.Getenv("TURSO_DATABASE_URL") + os.Getenv("TURSO_AUTH_TOKEN")

		database, err := sql.Open("libsql", url)
		if err != nil {
			log.Fatalf("open libsql: %v", err)
		}

		// Vercel runs each function instance single-digit concurrency in practice, and
		// the brand handler fans out to three queries at once.
		database.SetMaxOpenConns(8)
		database.SetMaxIdleConns(8)
		database.SetConnMaxIdleTime(5 * time.Minute)
		database.SetConnMaxLifetime(30 * time.Minute)

		pool = database
	})

	return pool
}

func GetDB() *sql.DB {
	return pool
}

// CREATE TABLE "User" (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     nickname VARCHAR(255) DEFAULT 'guest',
//     email VARCHAR(255) DEFAULT 'null',
//     password VARCHAR(255),
//     verified BOOLEAN DEFAULT FALSE,
//     cart JSON DEFAULT '{}',
//     favourites JSON DEFAULT '{}'
// );

// CREATE TABLE "Session" (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     userid INT REFERENCES "User"(id),
//     key VARCHAR(255) NOT NULL,
//     date TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// );

// CREATE TABLE "Brand" (
//     name VARCHAR(255),
//     description VARCHAR(255),
//     imgurl VARCHAR(255),
//     urlslug VARCHAR(255) PRIMARY KEY
// );

// CREATE TABLE "Collection" (
//     name VARCHAR(255),
//     description VARCHAR(255),
//     imgurl VARCHAR(255),
//     brand VARCHAR(255) REFERENCES "Brand"(urlslug),
//     urlslug VARCHAR(255) PRIMARY KEY
// );

// CREATE TABLE "Product" (
//     imgurl VARCHAR(255),
//     name VARCHAR(255),
//     price DOUBLE PRECISION,
//     urlslug VARCHAR(255) PRIMARY KEY,
//     description VARCHAR(255),
//     brand VARCHAR(255) REFERENCES "Brand"(urlslug),
//     collection VARCHAR(255) REFERENCES "Collection"(urlslug),
//	   type CHAR(1) CHECK (type IN ('m', 'w', 'k'))
// );

// CREATE TABLE "Review" (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     userid INT REFERENCES "User"(id),
//     producturlslug VARCHAR(255) REFERENCES "Product"(urlslug),
//     rating INT,
//     comment VARCHAR(255)
// );

// CREATE TABLE "Order" (
//     id INTEGER PRIMARY KEY AUTOINCREMENT,
//     userid INT REFERENCES "User"(id),
//     producturlslug VARCHAR(255) REFERENCES "Product"(urlslug),
//     quantity INT,
//     size VARCHAR(255),
//     date TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// );

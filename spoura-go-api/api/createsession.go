package api

import (
	"log"
	"net/http"
	"spoura/db"
	"spoura/funcs"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// sessionKeyLength is the number of base64 characters in a session key.
// 32 characters provide roughly 192 bits of entropy, well above the 60 bits
// used by earlier versions.
const sessionKeyLength = 32

// Create and return a new session key

func CreateSessionHandler(w http.ResponseWriter, r *http.Request) {
	NewSessionKey, err := funcs.GenerateRandomString(sessionKeyLength)
	if err != nil {
		log.Print("createsession: random key generation failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	encryptedStr, err := funcs.EncryptWithPrivateKey(NewSessionKey)
	if err != nil {
		log.Print("createsession: encryption failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	db := db.InitDB()

	result, err := db.Exec("INSERT INTO USER DEFAULT VALUES")
	if err != nil {
		log.Print("createsession: user insert failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	userID, err := result.LastInsertId()
	if err != nil {
		log.Print("createsession: user id lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if _, err = db.Exec("INSERT INTO SESSION(USERID, KEY) VALUES (?, ?)", userID, NewSessionKey); err != nil {
		log.Print("createsession: session insert failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "text/plain")
	funcs.SetPrivateNoStore(w)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(encryptedStr))
}

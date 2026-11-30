package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"spoura/db"
	"spoura/funcs"
	"spoura/types"
	"strings"

	_ "github.com/tursodatabase/libsql-client-go/libsql"
)

// maximum size of a request body handled by this endpoint
const maxUserRequestBody = 1 << 20 // 1 MiB

var errSessionNotFound = errors.New("session not found")

// rotateSession replaces the client's session key after authentication so a
// key planted before login cannot be reused afterwards (session fixation). It
// returns the encrypted replacement to hand back to the client.
func rotateSession(database *sql.DB, oldKey string, userID int) (string, error) {
	newKey, err := funcs.GenerateRandomString(sessionKeyLength)
	if err != nil {
		return "", err
	}

	result, err := database.Exec("UPDATE Session SET key = ?, userid = ? WHERE key = ?", newKey, userID, oldKey)
	if err != nil {
		return "", err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return "", err
	}
	if affected == 0 {
		return "", errSessionNotFound
	}

	return funcs.EncryptWithPrivateKey(newKey)
}

// Process session key if given, return user object
func UserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Expose-Headers", "X-Session-Key")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Bound the request body so oversized payloads cannot exhaust memory.
	r.Body = http.MaxBytesReader(w, r.Body, maxUserRequestBody)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Error reading request body", http.StatusBadRequest)
		return
	}

	var requestData map[string]string
	if err := json.Unmarshal(body, &requestData); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	email := requestData["email"]
	password := requestData["password"]
	rawSession := requestData["session"]

	session, err := funcs.DecryptSessionKey(rawSession)
	if err != nil {
		http.Error(w, funcs.ErrInvalidSessionKey.Error(), http.StatusUnauthorized)
		return
	}

	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 4 {
		http.Error(w, "Key not found in URL -> follow /api/user/method", http.StatusBadRequest)
		return
	}

	switch parts[3] {
	case "signup":
		if email == "" || password == "" {
			http.Error(w, "Email or password not given", http.StatusBadRequest)
			return
		}
		SignupHandler(w, r, email, password, session)
	case "logout":
		LogoutHandler(w, r, session)
	case "order":
		OrderHandler(w, r, session)
	default:
		if email == "" || password == "" {
			http.Error(w, "Email or password not given", http.StatusBadRequest)
			return
		}
		LoginHandler(w, r, email, password, session)
	}
}

func OrderHandler(w http.ResponseWriter, r *http.Request, session string) {
	db := db.InitDB()

	rows, err := db.Query("SELECT User.id FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", session)
	if err != nil {
		log.Print("order: session lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var user types.User
	found := false
	for rows.Next() {
		if err := rows.Scan(&user.ID); err != nil {
			log.Print("order: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		found = true
	}
	if err := rows.Err(); err != nil {
		log.Print("order: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	rows, err = db.Query("SELECT `Order`.producturlslug, `Order`.quantity, `Order`.size, `Order`.date FROM `Order` JOIN User ON `Order`.userid = User.id WHERE User.id = ?", user.ID)
	if err != nil {
		log.Print("order: order lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	orders := []types.Order{}
	for rows.Next() {
		var order types.Order
		if err := rows.Scan(&order.ProductURLSlug, &order.Quantity, &order.Size, &order.Date); err != nil {
			log.Print("order: order scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		orders = append(orders, order)
	}
	if err := rows.Err(); err != nil {
		log.Print("order: order rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(orders)
}

func SignupHandler(w http.ResponseWriter, r *http.Request, email string, password string, session string) {

	if !funcs.IsValidEmail(email) {
		http.Error(w, "Invalid email.", http.StatusBadRequest)
		return
	}

	if err := funcs.ValidatePassword(password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	db := db.InitDB()

	rows, err := db.Query("SELECT User.id FROM User WHERE email = ?", email)
	if err != nil {
		log.Print("signup: email lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var userEmailCheck types.User
	emailExists := false
	for rows.Next() {
		if err := rows.Scan(&userEmailCheck.ID); err != nil {
			log.Print("signup: email scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		emailExists = true
	}
	if err := rows.Err(); err != nil {
		log.Print("signup: email rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if emailExists {
		// Do not reveal whether an address is registered: reply exactly as we
		// would for a new address without touching the existing account. Run a
		// bcrypt hash so the response time does not distinguish the two paths.
		if _, err := funcs.Encrypt(password); err != nil {
			log.Print("signup: dummy password hashing failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Signed up."))
		return
	}

	// Get linked user from session and update email/password
	rows, err = db.Query("SELECT User.id, User.email, User.password FROM Session JOIN User ON Session.userid = User.id WHERE Session.key = ?", session)
	if err != nil {
		log.Print("signup: session lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var user types.User
	found := false
	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Email, &user.Password); err != nil {
			log.Print("signup: session scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		found = true
	}
	if err := rows.Err(); err != nil {
		log.Print("signup: session rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Invalid session.", http.StatusUnauthorized)
		return
	}

	// Signup is only for guest sessions. This prevents an authenticated user
	// from silently changing the account credentials without re-authenticating.
	if user.Email != nil && *user.Email != "" && *user.Email != "null" {
		http.Error(w, "This session is already linked to an account.", http.StatusConflict)
		return
	}

	newPass, err := funcs.Encrypt(password)
	if err != nil {
		log.Print("signup: password hashing failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	nickname := strings.Split(email, "@")[0]

	if _, err := db.Exec("UPDATE User SET email = ?, nickname = ?, password = ? WHERE id = ?", email, nickname, newPass, user.ID); err != nil {
		log.Print("signup: update failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	encryptedSession, err := rotateSession(db, session, user.ID)
	if err != nil {
		if errors.Is(err, errSessionNotFound) {
			http.Error(w, "Invalid session.", http.StatusUnauthorized)
			return
		}
		log.Print("signup: session rotation failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Session-Key", encryptedSession)
	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Signed up."))
}

func LoginHandler(w http.ResponseWriter, r *http.Request, email string, password string, session string) {
	if !funcs.IsValidEmail(email) {
		http.Error(w, "Invalid email or password.", http.StatusUnauthorized)
		return
	}

	// Check password and email
	db := db.InitDB()

	rows, err := db.Query("SELECT id, password FROM User WHERE email = ?", email)
	if err != nil {
		log.Print("login: user lookup failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var user types.User
	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Password); err != nil {
			log.Print("login: user scan failed:", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
	}
	if err := rows.Err(); err != nil {
		log.Print("login: user rows failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Always run a bcrypt comparison, even for unknown accounts, so the
	// response time does not reveal whether an email is registered.
	hash := []byte("$2a$10$7EqJtq98hPqEX7fNZaFWoOflQ0b5lQ0f5S6WmR8m1aQxj0U4iW7bK")
	if user.Password != nil {
		hash = []byte(*user.Password)
	}
	valid := funcs.EncryptCheck(password, string(hash))

	if user.Password == nil || !valid {
		http.Error(w, "Invalid email or password.", http.StatusUnauthorized)
		return
	}

	// Rotate the session key on login so a session key planted before
	// authentication cannot be used afterwards.
	encryptedSession, err := rotateSession(db, session, user.ID)
	if err != nil {
		if errors.Is(err, errSessionNotFound) {
			http.Error(w, "Invalid session.", http.StatusUnauthorized)
			return
		}
		log.Print("login: session rotation failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Session-Key", encryptedSession)

	funcs.SetPrivateNoStore(w)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Logged in."))
}

func LogoutHandler(w http.ResponseWriter, r *http.Request, session string) {
	db := db.InitDB()
	funcs.SetPrivateNoStore(w)

	// Delete the session rather than only detaching the user so the key cannot
	// be reused at all after logout.
	if _, err := db.Exec("DELETE FROM Session WHERE key = ?", session); err != nil {
		log.Print("logout: session delete failed:", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Logged out."))
}

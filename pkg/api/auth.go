package api

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthRequest struct {
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// SigninHandler handles POST /api/signin
func SigninHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, AuthResponse{Error: "Method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, AuthResponse{Error: "Invalid JSON format"}, http.StatusBadRequest)
		return
	}

	expectedPassword := os.Getenv("TODO_PASSWORD")
	if expectedPassword == "" {
		expectedPassword = "password"
	}

	if req.Password != expectedPassword {
		writeJSON(w, AuthResponse{Error: "Invalid password"}, http.StatusUnauthorized)
		return
	}

	token, err := generateJWT(req.Password)
	if err != nil {
		writeJSON(w, AuthResponse{Error: "Failed to generate token"}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, AuthResponse{Token: token}, http.StatusOK)
}

func generateJWT(password string) (string, error) {
	claims := jwt.MapClaims{
		"password_hash": hashPassword(password),
		"exp":           time.Now().Add(8 * time.Hour).Unix(),
		"iat":           time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	secret := os.Getenv("TODO_SECRET")
	if secret == "" {
		secret = "cra-zy&mon-key"
	}

	return token.SignedString([]byte(secret))
}

func hashPassword(password string) string {
	hash := 0
	for _, c := range password {
		hash = hash*31 + int(c)
	}
	return string(rune(hash))
}

// Auth middleware - checks authentication for protected endpoints
func Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if password is set in environment
		expectedPassword := os.Getenv("TODO_PASSWORD")
		if expectedPassword == "" {
			// No password set - skip authentication
			next(w, r)
			return
		}

		// Get JWT token from cookie
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		jwtToken := cookie.Value
		if jwtToken == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		// Validate token
		valid := validateJWT(jwtToken, expectedPassword)
		if !valid {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

func validateJWT(tokenString string, expectedPassword string) bool {
	secret := os.Getenv("TODO_SECRET")
	if secret == "" {
		secret = "your-secret-key"
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(secret), nil
	})

	if err != nil || !token.Valid {
		return false
	}

	// Verify password hash in claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok {
		storedHash, ok := claims["password_hash"].(string)
		if !ok {
			return false
		}
		return storedHash == hashPassword(expectedPassword)
	}

	return false
}

package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("clave_super_secreta")

// truct para claims (datos dentro del token)
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// endpoint de login para generer token
func login(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	password := r.URL.Query().Get("password")

	if username == "" || password == "" {
		http.Error(w, "Falta parametro nombre o contraseña", http.StatusBadRequest)
		return
	}

	// crear token
	expirationTime := time.Now().Add(5 * time.Minute)
	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		http.Error(w, "Error generando token", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(tokenString))
}

// endpoint que solo se accede si el token esta presente / vigente
func secureEndpoint(w http.ResponseWriter, r *http.Request) {
	tokenString := r.Header.Get("Authorization")
	if tokenString == "" {
		http.Error(w, "Token requerido", http.StatusUnauthorized)
		return
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return jwtKey, nil
	})

	if err != nil || !token.Valid {
		http.Error(w, "Token inválido", http.StatusUnauthorized)
		return
	}

	w.Write([]byte(fmt.Sprintf("Bienvenido %s, accediste al recurso seguro 🚀", claims.Username)))
}

func main() {
	http.HandleFunc("/login", login)
	http.HandleFunc("/secure", secureEndpoint)

	fmt.Println("Servidor escuchando en :8081")
	http.ListenAndServe(":8081", nil)
}

package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/mux"
)

type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

var jwtKey = []byte("clave_super_secreta")

func saludoHandler(w http.ResponseWriter, r *http.Request) {
	tokenString := r.Header.Get("Authorization")
	if tokenString == "" {
		http.Error(w, "Token requerido", http.StatusUnauthorized)
		return
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		return jwtKey, nil
	})

	if err != nil || !token.Valid {
		http.Error(w, "Token inválido", http.StatusUnauthorized)
		return
	}

	nombre := r.URL.Query().Get("nombre")
	if nombre == "" {
		http.Error(w, "Falta parametro nombre", http.StatusBadRequest)
		return
	}

	if nombre != claims.Username {
		http.Error(w, "El nombre no coincide con el token", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Hola, %s! El token es valido", nombre)
}


func NotFoundHandler(w http.ResponseWriter, r *http.Request){
	w.WriteHeader(http.StatusNotFound)
	fmt.Fprintf(w, "recurso no encontrado")
}



func main() {
 r := mux.NewRouter()
 
 r.HandleFunc("/saludo", saludoHandler).Methods("GET")

 r.NotFoundHandler = http.HandlerFunc(NotFoundHandler)

 fmt.Println("Servidor escuchando en puerto 8080")
 log.Fatal(http.ListenAndServe(":8080", r))
}

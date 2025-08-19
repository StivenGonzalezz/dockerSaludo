package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

func main() {
	authURL := os.Getenv("AUTH_URL")
	saludoURL := os.Getenv("SALUDO_URL")
	username := os.Getenv("USERNAME")
	password := os.Getenv("PASSWORD")

	if authURL == "" || saludoURL == "" {
		log.Fatal("AUTH_URL y SALUDO_URL deben estar configuradas")
	}

	// hago la peticion al endpoint de login con los params del .env y obteniendo el token
	loginURL := fmt.Sprintf("%s?username=%s&password=%s", authURL, username, password)
	resp, err := http.Get(loginURL)
	if err != nil {
		log.Fatal("Error en login:", err)
	}
	defer resp.Body.Close()

	tokenBytes, _ := io.ReadAll(resp.Body)
	token := string(tokenBytes)
	fmt.Println("Token recibido:", token)

	// con el token creado, hago la peticion al endpoint de saludo
	req, _ := http.NewRequest("GET", saludoURL+"?nombre="+username, nil)
	req.Header.Set("Authorization", token)

	client := &http.Client{}
	resp2, err := client.Do(req)
	if err != nil {
		log.Fatal("Error en saludo:", err)
	}
	defer resp2.Body.Close()

	body2, _ := io.ReadAll(resp2.Body)
	log.Println("Respuesta del servidor:", string(body2))
}

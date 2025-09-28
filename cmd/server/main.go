package main

import (
	"log"
	"net/http"

	"github.com/abhinandpn/QrGenerator/internal/api"
)

func main() {
	http.HandleFunc("/generate", api.GenerateHandler)
	http.HandleFunc("/generate-with-logo", api.GenerateWithLogoHandler)

	log.Println("🚀 QrGenerator running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

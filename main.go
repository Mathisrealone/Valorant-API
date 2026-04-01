package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()

	InitDB()

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", HomeHandler)
	http.HandleFunc("/toggle-favorite", ToggleFavoriteHandler)
	http.HandleFunc("/profile", ProfileHandler)
	http.HandleFunc("/logout", LogoutHandler)
	http.HandleFunc("/login", LoginHandler)
	http.HandleFunc("/register", RegisterHandler)
	http.HandleFunc("/agents", AgentsHandler)
	http.HandleFunc("/maps", MapsHandler)
	http.HandleFunc("/agents/", AgentDetailHandler)
	http.HandleFunc("/weapons", WeaponsHandler)
	http.HandleFunc("/weapons/", WeaponDetailHandler)
	http.HandleFunc("/update-rank", UpdateRankHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Serveur lancé sur : http://localhost:%s\n", port)

	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Erreur serveur : ", err)
	}
}

package main

import (
	"fmt"
	"log" // Ajouté pour gérer les erreurs proprement
	"net/http"
	"os" // Ajouté pour lire les variables d'environnement

	"github.com/joho/godotenv" // Ajouté (pense à faire 'go get github.com/joho/godotenv')
)

func main() {
	// 1. Charger le fichier .env (en local uniquement)
	// On ignore l'erreur car sur Render, le fichier n'existera pas
	_ = godotenv.Load()

	// 2. Initialiser la DB
	// Assure-toi que dans ta fonction InitDB(), tu utilises bien os.Getenv("DB_URL")
	InitDB()

	// 3. Gestion des fichiers statiques
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// 4. Les routes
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

	// 5. Rendre le PORT dynamique pour Render
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Port par défaut si on est en local sans .env
	}

	// 6. Lancement
	fmt.Printf("🚀 Serveur lancé sur : http://localhost:%s\n", port)

	// Utilisation de log.Fatal pour voir si le serveur plante au démarrage
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal("Erreur serveur : ", err)
	}
}

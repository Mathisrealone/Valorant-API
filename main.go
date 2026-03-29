package main

import (
	"fmt"
	"net/http"
)

func main() {
	InitDB()

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	// 1. Les routes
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

	// 2. Lancement
	fmt.Println("Serveur lancé sur : http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

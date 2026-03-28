package main

import (
	"fmt"
	"net/http"
)

func main() {

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	// 1. Les routes
	http.HandleFunc("/agents", AgentsHandler)
	http.HandleFunc("/maps", MapsHandler)
	http.HandleFunc("/agents/", AgentDetailHandler) // Le slash final est vital ici

	// 2. Lancement
	fmt.Println("Serveur lancé sur : http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

package main

import (
	"encoding/json"
	"html/template"
	"io"
	"net/http"
)

func AgentsHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://valorant-api.com/v1/agents")
	if err != nil {
		http.Error(w, "Erreur API", 500)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var records AgentResponse
	json.Unmarshal(data, &records)

	// On pointe vers le nouveau dossier /templates
	tmpl, _ := template.ParseFiles("templates/agents.html")
	tmpl.Execute(w, records)
}

func MapsHandler(w http.ResponseWriter, r *http.Request) {
	resp, err := http.Get("https://valorant-api.com/v1/maps")
	if err != nil {
		http.Error(w, "Erreur API", 500)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var records MapResponse
	json.Unmarshal(data, &records)

	tmpl, _ := template.ParseFiles("templates/maps.html")
	tmpl.Execute(w, records)
}

func AgentDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère le nom dans l'URL (ex: Jett)
	// On enlève "/agents/" du début de l'URL
	agentName := r.URL.Path[len("/agents/"):]

	// 2. On appelle l'API (on récupère tout pour filtrer)
	resp, _ := http.Get("https://valorant-api.com/v1/agents")
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var records AgentResponse
	json.Unmarshal(data, &records)

	// 3. On cherche l'agent qui a le bon nom
	var selectedAgent Agent
	for _, a := range records.Data {
		if a.Name == agentName {
			selectedAgent = a
			break
		}
	}

	// 4. On affiche le template de détail
	tmpl, _ := template.ParseFiles("templates/agent_detail.html")
	tmpl.Execute(w, selectedAgent)
}

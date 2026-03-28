package main

type Ability struct {
	Slot        string `json:"slot"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	DisplayIcon string `json:"displayIcon"`
}

type Role struct {
	DisplayName string `json:"displayName"`
	DisplayIcon string `json:"displayIcon"`
}

type Agent struct {
	Name        string    `json:"displayName"`
	Description string    `json:"description"`
	Portrait    string    `json:"fullPortrait"`
	Role        Role      `json:"role"`      // Ajout du rôle
	Abilities   []Ability `json:"abilities"` // Ajout de la liste des capacités
}

type AgentResponse struct {
	Data []Agent `json:"data"`
}

type Map struct {
	Name   string `json:"displayName"`
	Splash string `json:"splash"`
}

type MapResponse struct {
	Data []Map `json:"data"`
}

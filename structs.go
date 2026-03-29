package main

import "gorm.io/gorm" // N'oublie pas cet import en haut du fichier !

type Favorite struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"index"`
	ItemName string
	ItemType string // "agent", "skin", ou "map"
}

type GlobalData struct {
	User    string      // Le nom de l'utilisateur pour la navbar
	Content interface{} // N'importe quoi (Agents, Weapons, Maps, etc.)
}

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

type Skin struct {
	Name string `json:"displayName"`
	Icon string `json:"displayIcon"`
}

type WeaponStats struct {
	Price        int     `json:"cost"`
	Category     string  `json:"categoryText"`
	FireRate     float64 `json:"fireRate"`
	MagazineSize int     `json:"magazineSize"`
}

type Weapon struct {
	ID    string      `json:"uuid"`
	Name  string      `json:"displayName"`
	Icon  string      `json:"displayIcon"`
	Stats WeaponStats `json:"shopData"`
	Skins []Skin      `json:"skins"`
}

type WeaponResponse struct {
	Data []Weapon `json:"data"`
}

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
	DisplayName string `json:"displayName"`
	Splash      string `json:"splash"`
}

type MapResponse struct {
	Data []Map `json:"data"`
}

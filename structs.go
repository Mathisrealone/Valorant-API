package main

import "gorm.io/gorm"

// --- LES TABLES DE LA BASE DE DONNÉES ---

type User struct {
	gorm.Model
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
	RankName string `gorm:"column:rank_name"` // Le nom (ex: Gold 3)
	RankIcon string `gorm:"column:rank_icon"` // L'URL de l'image
	// Cette ligne dit à GORM : "Un utilisateur a plusieurs favoris"
	Favorites []Favorite `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}

type Favorite struct {
	gorm.Model      // Ajoute ID, CreatedAt, etc.
	UserID     uint `gorm:"index"` // La clé étrangère (l'ID du User)
	ItemName   string
	ItemType   string // "agent", "weapon", ou "map"
	ItemIcon   string
}

// --- LES STRUCTURES POUR L'AFFICHAGE (DATA) ---

type GlobalData struct {
	User    string      // Le nom (pour l'affichage "Bonjour Mathis")
	Content interface{} // Les agents, maps, etc.
}

// --- LES STRUCTURES POUR L'API VALORANT ---

type Tier struct {
	TierName  string `json:"tierName"`
	SmallIcon string `json:"smallIcon"`
	Rank      int    `json:"rank"`
}

type CompetitiveTierResponse struct {
	Data []struct {
		Tiers []Tier `json:"tiers"`
	} `json:"data"`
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
	Role        Role      `json:"role"`
	Abilities   []Ability `json:"abilities"`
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

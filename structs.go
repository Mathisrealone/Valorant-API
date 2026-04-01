package main

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username  string     `gorm:"unique;not null"`
	Password  string     `gorm:"not null"`
	RankName  string     `gorm:"column:rank_name"`
	RankIcon  string     `gorm:"column:rank_icon"`
	Favorites []Favorite `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE;"`
}

type Favorite struct {
	gorm.Model
	UserID   uint `gorm:"index"`
	ItemName string
	ItemType string
	ItemIcon string
}

type GlobalData struct {
	User    string
	Content interface{}
}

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

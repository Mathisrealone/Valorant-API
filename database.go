package main

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// Ta chaîne de connexion (DSN)
	dsn := "host=db.brgezpalinnhyrpytdjg.supabase.co user=postgres password=ruaI4zMoGwGy9Uly dbname=postgres port=5432 sslmode=disable"

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("❌ Erreur de connexion :", err)
		return
	}

	fmt.Println("✅ Connexion à Supabase réussie !")

	// On lance la migration pour toutes les tables en une seule ligne
	// Cela va créer ou mettre à jour les tables "users" et "favorites"
	err = DB.AutoMigrate(&User{}, &Favorite{})

	if err != nil {
		fmt.Println("❌ Erreur de migration :", err)
	} else {
		fmt.Println("📂 Tables Users et Favorites synchronisées !")
	}
}

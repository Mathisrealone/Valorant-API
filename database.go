package main

import (
	"fmt"
	"log"
	"os" // INDISPENSABLE pour lire le .env

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	// 1. On récupère la chaîne de connexion depuis les variables d'environnement
	dsn := os.Getenv("DB_URL")

	// Sécurité : si la variable est vide, on arrête tout avec un message clair
	if dsn == "" {
		log.Fatal("❌ ERREUR : La variable d'environnement DB_URL n'est pas définie dans le fichier .env")
	}

	var err error
	// 2. Connexion à Supabase
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("❌ Erreur de connexion à la base de données :", err)
		return
	}

	fmt.Println("✅ Connexion à Supabase réussie !")

	// 3. Migration des tables
	// GORM va créer les colonnes manquantes (comme ItemIcon) automatiquement
	err = DB.AutoMigrate(&User{}, &Favorite{})

	if err != nil {
		fmt.Println("❌ Erreur de migration :", err)
	} else {
		fmt.Println("📂 Tables Users et Favorites synchronisées !")
	}
}

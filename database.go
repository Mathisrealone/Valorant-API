package main

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {

	dsn := os.Getenv("DB_URL")

	if dsn == "" {
		log.Fatal("ERREUR : La variable d'environnement DB_URL n'est pas définie dans le fichier .env")
	}

	var err error

	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		fmt.Println("Erreur de connexion à la base de données :", err)
		return
	}

	fmt.Println("✅ Connexion à Supabase réussie !")

	err = DB.AutoMigrate(&User{}, &Favorite{})

	if err != nil {
		fmt.Println("❌ Erreur de migration :", err)
	} else {
		fmt.Println("📂 Tables Users et Favorites synchronisées !")
	}
}

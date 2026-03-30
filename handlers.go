package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	cookieID, err := r.Cookie("session_user_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var user User
	DB.Preload("Favorites").Where("id = ?", cookieID.Value).First(&user)

	// 1. Appel API avec un timeout ou une vérification d'erreur
	resp, err := http.Get("https://valorant-api.com/v1/competitivetiers?language=fr-FR")
	if err != nil {
		fmt.Println("Erreur API Valorant:", err)
		return
	}
	defer resp.Body.Close()

	var rankData CompetitiveTierResponse
	if err := json.NewDecoder(resp.Body).Decode(&rankData); err != nil {
		fmt.Println("Erreur décodage JSON:", err)
		return
	}

	// 2. Sécuriser la récupération des rangs
	var allTiers []Tier
	if len(rankData.Data) > 0 {
		// On prend le dernier set de rangs disponible (le plus récent)
		allTiers = rankData.Data[len(rankData.Data)-1].Tiers
	}

	// DEBUG : Regarde ton terminal ! Si c'est 0, le menu sera vide.
	fmt.Printf("Nombre de rangs trouvés : %d\n", len(allTiers))

	dataToSend := struct {
		User     User
		AllRanks []Tier
	}{
		User:     user,
		AllRanks: allTiers,
	}

	tmpl, _ := template.ParseFiles("templates/profile.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func ToggleFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On vérifie la connexion via le cookie d'ID
	cookie, err := r.Cookie("session_user_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// 2. On récupère l'ID
	var uID uint
	fmt.Sscanf(cookie.Value, "%d", &uID)

	itemName := r.FormValue("itemName")
	itemType := r.FormValue("itemType")
	itemIcon := r.FormValue("itemIcon") // 👈 NOUVEAU : On récupère l'URL de l'image ici !

	// Petit log pour vérifier que l'image est bien là
	fmt.Printf("⭐ Toggle Favori : %s (%s) | Icon: %s\n", itemName, itemType, itemIcon)

	var existing Favorite
	// 3. RECHERCHE PAR USER_ID
	result := DB.Where("user_id = ? AND item_name = ? AND item_type = ?", uID, itemName, itemType).First(&existing)

	if result.Error == nil {
		// Si trouvé, on supprime
		DB.Delete(&existing)
	} else {
		// Sinon, on crée le favori avec l'icône
		newFav := Favorite{
			UserID:   uID,
			ItemName: itemName,
			ItemType: itemType,
			ItemIcon: itemIcon, // 👈 NOUVEAU : On l'enregistre en DB
		}
		DB.Create(&newFav)
	}

	// On recharge la page précédente
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On supprime le cookie d'ID (le plus important pour la sécurité)
	cookieID := &http.Cookie{
		Name:   "session_user_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	}
	http.SetCookie(w, cookieID)

	// 2. On supprime le cookie du nom (pour l'affichage)
	cookieName := &http.Cookie{
		Name:   "user_name",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	}
	http.SetCookie(w, cookieName)

	// 3. Redirection vers le login
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// MODIFICATION ICI : On envoie une structure vide au lieu de "nil"
		// Cela permet à la Navbar de ne pas planter
		data := struct {
			User User
		}{
			User: User{}, // Un utilisateur vide (pas encore connecté)
		}

		tmpl, err := template.ParseFiles("templates/login.html", "templates/navbar.html")
		if err != nil {
			http.Error(w, "Template introuvable", 500)
			return
		}
		tmpl.Execute(w, data) // On envoie "data" au lieu de "nil"
		return
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		var user User
		result := DB.Where("username = ?", username).First(&user)

		if result.Error != nil {
			http.Error(w, "Utilisateur non trouvé", http.StatusUnauthorized)
			return
		}

		err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
		if err != nil {
			http.Error(w, "Mot de passe incorrect", http.StatusUnauthorized)
			return
		}

		// On stocke l'ID pour la sécurité (session_user_id)
		userIDStr := fmt.Sprintf("%d", user.ID)
		cookie := &http.Cookie{
			Name:     "session_user_id",
			Value:    userIDStr,
			Path:     "/",
			HttpOnly: true,
		}
		http.SetCookie(w, cookie)

		// On stocke le Nom pour la Navbar (user_name)
		nameCookie := &http.Cookie{
			Name:  "user_name",
			Value: user.Username,
			Path:  "/",
		}
		http.SetCookie(w, nameCookie)

		// Direction les agents une fois connecté !
		http.Redirect(w, r, "/agents", http.StatusSeeOther)
	}
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// MODIFICATION : On envoie une structure avec un User vide
		// pour que la Navbar ne plante pas en cherchant .User.Username
		data := struct {
			User User
		}{
			User: User{},
		}

		tmpl, err := template.ParseFiles("templates/register.html", "templates/navbar.html")
		if err != nil {
			http.Error(w, "Template register.html introuvable", 500)
			return
		}
		tmpl.Execute(w, data) // On passe 'data' au lieu de 'nil'
		return
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		// 1. Hachage du mot de passe
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

		// 2. Création de l'utilisateur
		user := User{
			Username: username,
			Password: string(hashedPassword),
		}

		result := DB.Create(&user)
		if result.Error != nil {
			http.Error(w, "Pseudo déjà pris ou erreur base de données", http.StatusBadRequest)
			return
		}

		// 3. CONNEXION AUTOMATIQUE
		// On utilise l'ID généré par GORM
		userIDStr := fmt.Sprintf("%d", user.ID)

		http.SetCookie(w, &http.Cookie{
			Name:     "session_user_id",
			Value:    userIDStr,
			Path:     "/",
			HttpOnly: true,
		})

		http.SetCookie(w, &http.Cookie{
			Name:  "user_name",
			Value: user.Username,
			Path:  "/",
		})

		// 4. Redirection
		http.Redirect(w, r, "/agents", http.StatusSeeOther)
	}
}

func WeaponsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Appel API Armes
	resp, err := http.Get("https://valorant-api.com/v1/weapons?language=fr-FR")
	if err != nil {
		http.Error(w, "Impossible de contacter l'API", 503)
		return
	}
	defer resp.Body.Close()

	// 2. Décodage
	var records WeaponResponse
	if err := json.NewDecoder(resp.Body).Decode(&records); err != nil {
		http.Error(w, "Erreur de décodage", 500)
		return
	}

	// 3. RÉCUPÉRATION DE L'OBJET USER (Pour la Navbar)
	var user User
	if cookie, err := r.Cookie("session_user_id"); err == nil {
		// On va chercher Albert avec son ID dans la DB
		DB.First(&user, "id = ?", cookie.Value)
	}

	// 4. Préparation du paquet de données
	dataToSend := struct {
		User    User
		Weapons []Weapon
	}{
		User:    user,         // Albert pour la Navbar
		Weapons: records.Data, // La liste des armes pour la page
	}

	// 5. Affichage
	tmpl, err := template.ParseFiles("templates/weapons.html", "templates/navbar.html")
	if err != nil {
		http.Error(w, "Erreur template", 500)
		return
	}
	tmpl.Execute(w, dataToSend)
}

func WeaponDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère le nom de l'arme dans l'URL
	weaponName := r.URL.Path[len("/weapons/"):]

	// 2. Appel API
	resp, err := http.Get("https://valorant-api.com/v1/weapons?language=fr-FR")
	if err != nil {
		http.Error(w, "Erreur API", 500)
		return
	}
	defer resp.Body.Close()

	var records WeaponResponse
	json.NewDecoder(resp.Body).Decode(&records)

	// 3. On cherche l'arme correspondante
	var selectedWeapon Weapon
	for _, wpn := range records.Data {
		if wpn.Name == weaponName {
			selectedWeapon = wpn
			break
		}
	}

	// 4. RÉCUPÉRATION DE L'OBJET USER (Le secret pour Albert)
	var user User
	if cookie, err := r.Cookie("session_user_id"); err == nil {
		DB.First(&user, "id = ?", cookie.Value)
	}

	// 5. ON EMBALLE TOUT (On utilise les mêmes noms que dans ton HTML !)
	dataToSend := struct {
		User   User
		Weapon Weapon
	}{
		User:   user,           // Pour {{.User}} et la Navbar
		Weapon: selectedWeapon, // Pour {{.Weapon}} dans ton HTML
	}

	// 6. Affichage
	tmpl, err := template.ParseFiles("templates/weapon_detail.html", "templates/navbar.html")
	if err != nil {
		http.Error(w, "Erreur template", 500)
		return
	}
	tmpl.Execute(w, dataToSend)
}

func AgentsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Récupération des agents
	resp, err := http.Get("https://valorant-api.com/v1/agents?isPlayableCharacter=true&language=fr-FR")
	if err != nil {
		http.Error(w, "Impossible de récupérer les agents", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	var records AgentResponse
	json.NewDecoder(resp.Body).Decode(&records)

	// 2. RÉCUPÉRATION DE L'UTILISATEUR (Indispensable pour Albert)
	// On récupère l'ID depuis le cookie de session (comme dans le profil)
	var user User
	if cookie, err := r.Cookie("session_user_id"); err == nil {
		DB.First(&user, "id = ?", cookie.Value)
	}

	// 3. Préparation du paquet de données (Même format que le profil !)
	dataToSend := struct {
		User   User
		Agents []Agent
	}{
		User:   user,
		Agents: records.Data,
	}

	// 4. Rendu
	tmpl, err := template.ParseFiles("templates/agents.html", "templates/navbar.html")
	if err != nil {
		http.Error(w, "Erreur template", 500)
		return
	}
	tmpl.Execute(w, dataToSend)
}

func MapsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Récupération des Maps via l'API
	resp, err := http.Get("https://valorant-api.com/v1/maps?language=fr-FR")
	if err != nil {
		http.Error(w, "Erreur API Maps", 500)
		return
	}
	defer resp.Body.Close()

	var records MapResponse
	json.NewDecoder(resp.Body).Decode(&records)

	// 2. RÉCUPÉRATION DE L'OBJET USER (Pour Albert)
	var user User
	if cookie, err := r.Cookie("session_user_id"); err == nil {
		// On cherche l'utilisateur complet en base de données
		DB.First(&user, "id = ?", cookie.Value)
	}

	// 3. Préparation du paquet de données harmonisé
	dataToSend := struct {
		User User
		Maps []Map
	}{
		User: user,         // Le "dossier" Albert pour la Navbar
		Maps: records.Data, // La liste des maps pour la page
	}

	// 4. Affichage du template
	tmpl, err := template.ParseFiles("templates/maps.html", "templates/navbar.html")
	if err != nil {
		http.Error(w, "Erreur template", 500)
		return
	}
	tmpl.Execute(w, dataToSend)
}

func AgentDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère le nom dans l'URL
	agentName := r.URL.Path[len("/agents/"):]

	// 2. On appelle l'API
	resp, _ := http.Get("https://valorant-api.com/v1/agents?isPlayableCharacter=true&language=fr-FR")
	defer resp.Body.Close()

	var records AgentResponse
	json.NewDecoder(resp.Body).Decode(&records)

	// 3. On cherche l'agent sélectionné
	var selectedAgent Agent
	for _, a := range records.Data {
		if a.Name == agentName {
			selectedAgent = a
			break
		}
	}

	// 4. RÉCUPÉRATION DE L'OBJET USER (Le secret d'Albert)
	var user User
	if cookie, err := r.Cookie("session_user_id"); err == nil {
		DB.First(&user, "id = ?", cookie.Value)
	}

	// 5. PAQUET DE DONNÉES HARMONISÉ
	dataToSend := struct {
		User  User
		Agent Agent
	}{
		User:  user,          // Pour la Navbar
		Agent: selectedAgent, // Pour le détail de l'agent
	}

	// 6. Affichage
	tmpl, _ := template.ParseFiles("templates/agent_detail.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func UpdateRankHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// 1. Récupérer l'ID
	cookie, err := r.Cookie("session_user_id")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// 2. Récupérer les données du formulaire
	newRankName := r.FormValue("rank_name")
	newRankIcon := r.FormValue("rank_icon")

	// LOG de contrôle (Vérifie bien que l'URL de l'icon n'est pas vide dans ton terminal)
	fmt.Printf("Mise à jour demandée : %s | Icon : %s\n", newRankName, newRankIcon)

	// 3. MISE À JOUR SÉCURISÉE
	var user User
	// On récupère l'utilisateur existant
	if err := DB.First(&user, "id = ?", cookie.Value).Error; err != nil {
		fmt.Println("Erreur : Utilisateur introuvable", err)
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	// On change les valeurs manuellement
	user.RankName = newRankName
	user.RankIcon = newRankIcon

	// On sauvegarde l'objet complet (cela mettra à jour rank_name et rank_icon)
	if err := DB.Save(&user).Error; err != nil {
		fmt.Println("Erreur lors de la sauvegarde GORM:", err)
	} else {
		fmt.Println("✅ Base de données mise à jour avec succès !")
	}

	// 4. Redirection
	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	var user User
	var username string // On crée une variable pour le nom

	if cookie, err := r.Cookie("session_user_id"); err == nil {
		// On récupère l'utilisateur
		if err := DB.First(&user, "id = ?", cookie.Value).Error; err == nil {
			username = user.Username // On remplit le nom si l'utilisateur existe
		}
	}

	// ON CRÉE LA STRUCTURE EXACTE QUE TA NAVBAR VEUT
	data := struct {
		Username string // Ta navbar utilise .Username
	}{
		Username: username,
	}

	// Chargement des fichiers
	tmpl, err := template.ParseFiles("templates/home.html", "templates/navbar.html")
	if err != nil {
		log.Printf("ERREUR PARSING : %v", err)
		http.Error(w, "Erreur de template", 500)
		return
	}

	// Exécution
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Printf("ERREUR EXECUTION : %v", err)
	}
}

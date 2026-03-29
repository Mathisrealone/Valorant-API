package main

import (
	"encoding/json"
	"html/template"
	"io"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	var favs []Favorite
	DB.Where("username = ?", cookie.Value).Find(&favs)

	data := struct {
		User      string
		Favorites []Favorite
	}{
		User:      cookie.Value,
		Favorites: favs,
	}

	tmpl, _ := template.ParseFiles("templates/profile.html", "templates/navbar.html")
	tmpl.Execute(w, data)
}

func ToggleFavoriteHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On vérifie si l'utilisateur est connecté
	cookie, err := r.Cookie("session_user")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	username := cookie.Value
	itemName := r.FormValue("itemName") // Nom de l'agent, skin ou map
	itemType := r.FormValue("itemType") // "agent", "skin" ou "map"

	var existing Favorite
	// On cherche si ce favori existe déjà pour cet utilisateur
	result := DB.Where("username = ? AND item_name = ? AND item_type = ?", username, itemName, itemType).First(&existing)

	if result.Error == nil {
		// Si on le trouve, on le supprime (Un-favorite)
		DB.Delete(&existing)
	} else {
		// Sinon, on l'ajoute
		newFav := Favorite{
			Username: username,
			ItemName: itemName,
			ItemType: itemType,
		}
		DB.Create(&newFav)
	}

	// On recharge la page où on était
	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// On crée un cookie avec le même nom, mais avec une durée de vie expirée
	cookie := &http.Cookie{
		Name:   "session_user",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // -1 signifie "supprime-moi immédiatement"
	}
	http.SetCookie(w, cookie)

	// On redirige l'utilisateur vers la page d'accueil ou de login
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, _ := template.ParseFiles("templates/login.html", "templates/navbar.html")
		tmpl.Execute(w, nil)
		return
	}

	if r.Method == "POST" {
		username := r.FormValue("username")
		password := r.FormValue("password")

		var user User
		// 1. On cherche l'utilisateur dans la DB par son pseudo
		result := DB.Where("username = ?", username).First(&user)

		if result.Error != nil {
			// Si l'utilisateur n'existe pas dans la base
			http.Error(w, "Utilisateur non trouvé", http.StatusUnauthorized)
			return
		}

		// 2. ÉTAPE SÉCURITÉ : COMPARAISON DES HASHES
		// On compare le mot de passe tapé (password) avec le hash de la DB (user.Password)
		err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))

		if err != nil {
			// Si le mot de passe est faux, bcrypt renvoie une erreur
			http.Error(w, "Mot de passe incorrect", http.StatusUnauthorized)
			return
		}

		// 3. CRÉATION DE LA SESSION (si le mot de passe est bon)
		cookie := &http.Cookie{
			Name:     "session_user",
			Value:    user.Username,
			Path:     "/",
			HttpOnly: true, // Petite sécurité en plus pour empêcher le JS de lire le cookie
		}
		http.SetCookie(w, cookie)

		// 4. Redirection vers les agents
		http.Redirect(w, r, "/agents", http.StatusSeeOther)
	}
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	// Si on arrive sur la page normalement (Lien ou URL)
	if r.Method == "GET" {
		tmpl, _ := template.ParseFiles("templates/register.html", "templates/navbar.html")
		tmpl.Execute(w, nil)
		return
	}

	// Si on clique sur le bouton "S'inscrire" (Envoi du formulaire)
	if r.Method == "POST" {
		user := r.FormValue("username")
		pass := r.FormValue("password")

		// --- ÉTAPE SÉCURITÉ : HACHAGE ---
		// On transforme "1234" en quelque chose comme "$2a$10$XyZ..."
		// Le "DefaultCost" est un bon équilibre entre sécurité et vitesse
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Erreur lors du hachage du mot de passe", 500)
			return
		}

		// On crée l'objet utilisateur avec le mot de passe HACHÉ
		newUser := User{
			Username: user,
			Password: string(hashedPassword),
		}

		// On l'enregistre dans la DB Supabase
		result := DB.Create(&newUser)

		if result.Error != nil {
			// Si le pseudo existe déjà
			http.Error(w, "Ce nom d'utilisateur est déjà utilisé.", http.StatusBadRequest)
			return
		}

		// Une fois inscrit, on l'envoie vers la page de connexion
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func WeaponsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Appel API Armes
	resp, _ := http.Get("https://valorant-api.com/v1/weapons")
	defer resp.Body.Close()
	var weapons WeaponResponse // Ta struct existante
	data, _ := io.ReadAll(resp.Body)
	json.Unmarshal(data, &weapons)

	// 2. Récupérer l'utilisateur
	cookie, err := r.Cookie("session_user")
	var loggedUser string
	if err == nil {
		loggedUser = cookie.Value
	}

	// 3. Envoyer le paquet global
	dataToSend := GlobalData{
		User:    loggedUser,
		Content: weapons,
	}

	tmpl, _ := template.ParseFiles("templates/weapons.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func WeaponDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère le nom de l'arme dans l'URL
	weaponName := r.URL.Path[len("/weapons/"):]

	// 2. Appel API
	resp, _ := http.Get("https://valorant-api.com/v1/weapons")
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)

	var records WeaponResponse
	json.Unmarshal(data, &records)

	// 3. On cherche l'arme correspondante
	var selectedWeapon Weapon
	for _, wpn := range records.Data {
		if wpn.Name == weaponName {
			selectedWeapon = wpn
			break
		}
	}

	// 4. RÉCUPÉRATION DU COOKIE (Session)
	cookie, err := r.Cookie("session_user")
	var loggedUser string
	if err == nil {
		loggedUser = cookie.Value
	}

	// 5. ON EMBALLE TOUT DANS GLOBALDATA
	dataToSend := GlobalData{
		User:    loggedUser,
		Content: selectedWeapon,
	}

	// 6. Affichage avec le paquet dataToSend
	tmpl, _ := template.ParseFiles("templates/weapon_detail.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func AgentsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère les agents sur l'API
	resp, err := http.Get("https://valorant-api.com/v1/agents")
	if err != nil {
		http.Error(w, "Erreur API", 500)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var records AgentResponse
	json.Unmarshal(data, &records)

	// 2. On regarde si l'utilisateur est connecté (via le cookie)
	cookie, err := r.Cookie("session_user")
	var loggedUser string
	if err == nil {
		loggedUser = cookie.Value
	}

	// 3. ON UTILISE LA STRUCTURE COMMUNE DE structs.go
	// On met "records" dans Content
	dataToSend := GlobalData{
		User:    loggedUser,
		Content: records,
	}

	// 4. On envoie TOUT au template
	tmpl, _ := template.ParseFiles("templates/agents.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func MapsHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Récupération des Maps via l'API
	resp, err := http.Get("https://valorant-api.com/v1/maps")
	if err != nil {
		http.Error(w, "Erreur API Maps", 500)
		return
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var records MapResponse // Assure-toi que cette struct existe dans structs.go
	json.Unmarshal(data, &records)

	// 2. Vérification de la session (Cookie)
	cookie, err := r.Cookie("session_user")
	var loggedUser string
	if err == nil {
		loggedUser = cookie.Value
	}

	// 3. Préparation du paquet global
	// On met les maps dans "Content" et le nom dans "User"
	dataToSend := GlobalData{
		User:    loggedUser,
		Content: records,
	}

	// 4. Affichage du template
	tmpl, _ := template.ParseFiles("templates/maps.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

func AgentDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 1. On récupère le nom dans l'URL
	agentName := r.URL.Path[len("/agents/"):]

	// 2. On appelle l'API
	resp, _ := http.Get("https://valorant-api.com/v1/agents")
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	var records AgentResponse
	json.Unmarshal(data, &records)

	// 3. On cherche l'agent
	var selectedAgent Agent
	for _, a := range records.Data {
		if a.Name == agentName {
			selectedAgent = a
			break
		}
	}

	// 4. RÉCUPÉRER L'UTILISATEUR (Session)
	cookie, err := r.Cookie("session_user")
	var loggedUser string
	if err == nil {
		loggedUser = cookie.Value
	}

	// 5. PAQUET GLOBAL
	dataToSend := GlobalData{
		User:    loggedUser,
		Content: selectedAgent, // Ici Content est un seul objet "Agent"
	}

	// 6. Affichage
	tmpl, _ := template.ParseFiles("templates/agent_detail.html", "templates/navbar.html")
	tmpl.Execute(w, dataToSend)
}

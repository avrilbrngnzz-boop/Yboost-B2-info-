package yboost

import (
	"database/sql"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func validatePasswordComposition(userInfos *UserInfos) {
	if !isValidPassword(userInfos.Password, 0) {
		userInfos.PrintError = "La composition du mot de passe ne respecte pas les critères attendus. Veuillez réessayer."
	}
}

func processLogin(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	var comparePasswordHash string
	var userID int64

	var err error
	if strings.Contains(userInfos.EmailOrUsername, "@") {
		userInfos.Email = userInfos.EmailOrUsername
		err = db.QueryRow("SELECT id, username, password_hash FROM Users WHERE email=?", userInfos.Email).Scan(&userID, &userInfos.Username, &comparePasswordHash)
	} else {
		userInfos.Username = userInfos.EmailOrUsername
		err = db.QueryRow("SELECT id, email, password_hash FROM Users WHERE username=?", userInfos.Username).Scan(&userID, &userInfos.Email, &comparePasswordHash)
	}
	if err != nil {
		if err != sql.ErrNoRows {
			ErrorLogger.Printf("Erreur de recherche du compte lors de la connexion: %v", err)
		}
		userInfos.PrintError = "Email ou mot de passe incorrect."
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}
	userInfos.UserID = userID

	if bcrypt.CompareHashAndPassword([]byte(comparePasswordHash), []byte(userInfos.Password)) == nil {
		userInfos.PrintError = ""
		sessionToken := GenerateToken(userInfos.Email)

		if _, err := db.Exec("DELETE FROM Session WHERE user_id = ?", userID); err != nil {
			ErrorLogger.Printf("Erreur de suppression de l'ancienne session: %v", err)
			SetFlash(w, "error", "Impossible de créer une session. Veuillez réessayer.")
			http.Redirect(w, r, "/connexion", http.StatusSeeOther)
			return
		}
		_, err := db.Exec("INSERT INTO Session (user_id, token) VALUES (?, ?)", userID, sessionToken)
		if err != nil {
			ErrorLogger.Printf("Erreur création session DB: %v", err)
			SetFlash(w, "error", "Impossible de créer une session. Veuillez réessayer.")
			http.Redirect(w, r, "/connexion", http.StatusSeeOther)
			return
		}

		http.SetCookie(w, &http.Cookie{
			Name:     "session_token",
			Value:    sessionToken,
			Path:     "/",
			HttpOnly: true,
			MaxAge:   86400,
		})

		http.Redirect(w, r, "/home", http.StatusSeeOther)
	} else {
		userInfos.PrintError = "Email ou mot de passe incorrect."
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
	}
}

func processRegistration(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.PrintError = ""

	if !isValidUsername(userInfos.Username) {
		userInfos.PrintError = "Le seul caractère spécial autorisé pour le nom d'utilisateur est _ . Veuillez réessayer."
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	if !isValidEmail(userInfos.Email) {
		userInfos.PrintError = "Le format du mail est incorrecte. Veuillez réessayer."
		SetFlash(w, "error", userInfos.PrintError)
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	validatePasswordComposition(userInfos)
	if userInfos.PrintError != "" {
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	if len(userInfos.Password) < 12 {
		userInfos.PrintError = "La taille du mot de passe doit être d'au moins 12 caractères."
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	if userInfos.Password != userInfos.ConfirmPassword {
		userInfos.PrintError = "Les mots de passe ne correspondent pas."
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(userInfos.Password), bcrypt.DefaultCost)
	if err != nil {
		ErrorLogger.Printf("Erreur de hachage du mot de passe lors de l'inscription: %v", err)
		SetFlash(w, "error", "Impossible de créer le compte. Veuillez réessayer plus tard.")
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	res, err := db.Exec("INSERT INTO Users (username, email, password_hash) VALUES (?, ?, ?)", userInfos.Username, userInfos.Email, string(passwordHash))
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "email") && strings.Contains(errMsg, "unique") {
			userInfos.PrintError = "Cet email est déjà utilisé."
		} else if strings.Contains(errMsg, "username") && strings.Contains(errMsg, "unique") {
			userInfos.PrintError = "Ce nom d'utilisateur est déjà utilisé."
		} else {
			userInfos.PrintError = "Impossible de créer le compte. Veuillez réessayer plus tard."
		}
		SetFlash(w, "error", userInfos.PrintError)
		userInfos.PrintError = ""
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		ErrorLogger.Printf("Erreur de récupération de l'identifiant du compte créé: %v", err)
		SetFlash(w, "error", "Compte créé, mais connexion impossible. Veuillez vous connecter.")
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}
	token := GenerateToken(userInfos.Email)
	if _, err := db.Exec("INSERT INTO Session (user_id, token) VALUES (?, ?)", lastID, token); err != nil {
		ErrorLogger.Printf("Erreur création session après inscription: %v", err)
		SetFlash(w, "error", "Compte créé, mais connexion impossible. Veuillez vous connecter.")
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})

	userInfos.UserID = lastID

	userInfos.PrintError = ""
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

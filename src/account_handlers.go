package yboost

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func editusernameHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}
	userInfos.EditedUsername = r.FormValue("editedusername")
	updateUsername(userInfos)
	PushAccountFlash(w, userInfos)
	http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
}

func editemailHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}
	userInfos.EditedEmail = r.FormValue("editedemail")
	updateEmail(userInfos)
	PushAccountFlash(w, userInfos)
	http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
}

func editpasswordHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}
	userInfos.EditedPassword = r.FormValue("editedpassword")
	userInfos.ConfirmEditedPassword = r.FormValue("confeditedpassword")
	updatePassword(userInfos)
	passwordUpdated := userInfos.PrintError == "Mot de passe modifié avec succès."
	PushAccountFlash(w, userInfos)

	if passwordUpdated {
		logoutHandler(w, r, userInfos)
	} else {
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
	}
}

func deleteaccountHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}
	userInfos.DeleteAccountPassword = r.FormValue("deleteaccountpassword")
	deleteAccount(userInfos)
	accountDeleted := userInfos.PrintError == "Compte supprimé avec succès."
	PushAccountFlash(w, userInfos)
	if accountDeleted {
		clearSessionCookie(w)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
}

func addProfilePictureHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}

	err := r.ParseMultipartForm(10 << 20) // 10MB max
	if err != nil {
		SetFlash(w, "error", "Erreur lors de l'upload.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}

	file, handler, err := r.FormFile("addPP")
	if err != nil {
		SetFlash(w, "error", "Erreur lors de la récupération du fichier.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(handler.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		SetFlash(w, "error", "Format non supporté (Utilisez PNG ou JPG).")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}

	ppDir := filepath.Join("static", "pp")
	if err := os.MkdirAll(ppDir, 0755); err != nil {
		ErrorLogger.Printf("Erreur de création du dossier photo de profil: %v", err)
		SetFlash(w, "error", "Erreur lors de la sauvegarde.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}

	out, err := os.CreateTemp(ppDir, fmt.Sprintf("PPofNum%d-*%s", userInfos.UserID, ext))
	if err != nil {
		SetFlash(w, "error", "Erreur lors de la sauvegarde.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}
	path := out.Name()
	if _, err := io.Copy(out, file); err != nil {
		out.Close()
		os.Remove(path)
		ErrorLogger.Printf("Erreur d'écriture de la photo de profil: %v", err)
		SetFlash(w, "error", "Erreur lors de la sauvegarde.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}
	if err := out.Close(); err != nil {
		os.Remove(path)
		ErrorLogger.Printf("Erreur de fermeture de la photo de profil: %v", err)
		SetFlash(w, "error", "Erreur lors de la sauvegarde.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}

	filename := filepath.Base(path)
	ppURL := "/static/pp/" + filename
	if err := updateProfilePicture(userInfos.Email, ppURL); err != nil {
		os.Remove(path)
		ErrorLogger.Printf("Erreur de mise à jour de la photo de profil en base: %v", err)
		SetFlash(w, "error", "Erreur lors de la sauvegarde.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}
	if err := removeOldProfilePicture(userInfos); err != nil {
		ErrorLogger.Printf("Erreur de suppression de l'ancienne photo de profil: %v", err)
	}
	userInfos.ProfilePictureURL = ppURL

	SetFlash(w, "success", "Photo de profil mise à jour.")
	http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
}

func deleteProfilePictureHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !requireAccountPost(w, r, userInfos) {
		return
	}
	if err := updateProfilePicture(userInfos.Email, ""); err != nil {
		ErrorLogger.Printf("Erreur de suppression de la photo de profil en base: %v", err)
		SetFlash(w, "error", "Erreur lors de la suppression.")
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return
	}
	if err := removeOldProfilePicture(userInfos); err != nil {
		ErrorLogger.Printf("Erreur de suppression de l'ancienne photo de profil: %v", err)
	}
	userInfos.ProfilePictureURL = ""
	SetFlash(w, "success", "Photo de profil supprimée.")
	http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
}

func requireAccountPost(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) bool {
	if !userInfos.IsConnected || userInfos.Email == "" {
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return false
	}
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/editaccount", http.StatusSeeOther)
		return false
	}
	return true
}

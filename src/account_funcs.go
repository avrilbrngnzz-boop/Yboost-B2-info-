package yboost

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func updateUsername(userInfos *UserInfos) {
	if userInfos.EditedUsername == "" {
		return
	}

	if !isValidUsername(userInfos.EditedUsername) {
		userInfos.PrintError = "Le seul caractère spécial autorisé est _ ."
		return
	}

	_, err := db.Exec("UPDATE Users SET username=? WHERE email=?", userInfos.EditedUsername, userInfos.Email)
	if err != nil {
		userInfos.PrintError = "Ce pseudo est déjà utilisé."
		return
	}
	userInfos.Username = userInfos.EditedUsername
	userInfos.PrintError = "Pseudo mis à jour."
}

func updateEmail(userInfos *UserInfos) {
	if userInfos.EditedEmail == "" {
		return
	}
	if !isValidEmail(userInfos.EditedEmail) {
		userInfos.PrintError = "Le format du mail est incorrecte. Veuillez réessayer"
		return
	}

	_, err := db.Exec("UPDATE Users SET email=? WHERE email=?", userInfos.EditedEmail, userInfos.Email)
	if err != nil {
		userInfos.PrintError = "Cette adresse email est déjà utilisée."
		return
	}
	userInfos.Email = userInfos.EditedEmail
	userInfos.PrintError = "Email mis à jour."
}

func updatePassword(userInfos *UserInfos) {
	userInfos.PrintError = ""

	if userInfos.EditedPassword != userInfos.ConfirmEditedPassword {
		userInfos.PrintError = "Les mots de passe ne correspondent pas."
		return
	}

	if !isValidPassword(userInfos.EditedPassword, 12) {
		userInfos.PrintError = "La composition du mot de passe ne respecte pas les critères attendus."
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(userInfos.EditedPassword), bcrypt.DefaultCost)
	if err != nil {
		userInfos.PrintError = "Erreur lors du hachage du mot de passe."
		return
	}

	_, err = db.Exec("UPDATE Users SET password_hash=? WHERE email=?", string(hash), userInfos.Email)
	if err != nil {
		userInfos.PrintError = "Erreur lors de la mise à jour en base de données."
		return
	}

	userInfos.PrintError = "Mot de passe modifié avec succès."
}

func deleteAccount(userInfos *UserInfos) {
	var comparePasswordHash string
	err := db.QueryRow("SELECT password_hash FROM Users WHERE email=?", userInfos.Email).Scan(&comparePasswordHash)
	if err != nil {
		userInfos.PrintError = "Erreur lors de la récupération du compte."
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(comparePasswordHash), []byte(userInfos.DeleteAccountPassword)) != nil {
		userInfos.PrintError = "Mot de passe incorrect. Impossible de supprimer le compte."
		return
	}

	_, err = db.Exec("DELETE FROM Users WHERE email=?", userInfos.Email)
	if err != nil {
		userInfos.PrintError = "Erreur lors de la suppression."
		return
	}
	if err := removeOldProfilePicture(userInfos); err != nil {
		ErrorLogger.Printf("Erreur de suppression de la photo de profil du compte: %v", err)
	}

	userInfos.PrintError = "Compte supprimé avec succès."
}

func updateProfilePicture(email string, ppURL string) error {
	_, err := db.Exec("UPDATE Users SET photo_profil = ? WHERE email = ?", ppURL, email)
	return err
}

func removeOldProfilePicture(userInfos *UserInfos) error {
	const profilePicturePrefix = "/static/pp/"
	if !strings.HasPrefix(userInfos.ProfilePictureURL, profilePicturePrefix) {
		return nil
	}
	filename := strings.TrimPrefix(userInfos.ProfilePictureURL, profilePicturePrefix)
	if filename == "" || filepath.Base(filename) != filename || filename == "defaultPP.png" {
		return nil
	}
	err := os.Remove(filepath.Join("static", "pp", filename))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

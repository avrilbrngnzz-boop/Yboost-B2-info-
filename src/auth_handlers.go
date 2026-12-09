package yboost

import (
	"html/template"
	"log"
	"net/http"
)

func connexionHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	LoadFlash(w, r, userInfos)

	tmpl, err := template.ParseFiles("pages/connexion.html", "tmpl/header.html", "tmpl/footer.html")
	if err != nil {
		log.Printf("Erreur template login : %v", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "connexion.html", userInfos); err != nil {
		log.Printf("Erreur rendu template login : %v", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
	}
}

func checkloginHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.EmailOrUsername = r.FormValue("email_Username")
	userInfos.Password = r.FormValue("password")

	processLogin(w, r, userInfos)
}

func checkregisterHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	userInfos.Username = r.FormValue("username")
	userInfos.Email = r.FormValue("email")
	userInfos.Password = r.FormValue("password")
	userInfos.ConfirmPassword = r.FormValue("confirmpassword")
	processRegistration(w, r, userInfos)
}

func editaccountHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if !userInfos.IsConnected {
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}
	LoadFlash(w, r, userInfos)

	tmpl, err := template.ParseFiles("pages/account.html", "tmpl/header.html", "tmpl/footer.html")
	if err != nil {
		log.Printf("Erreur template account : %v", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "account.html", userInfos); err != nil {
		log.Printf("Erreur rendu template account : %v", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
	}
}

func logoutHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	SetFlash(w, "success", "Déconnecté avec succès.")
	clearSessionCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}

package yboost

import (
	"html/template"
	"net/http"
)

func initHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

func homeHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	tmpl, err := template.ParseFiles("pages/home.html", "tmpl/header.html", "tmpl/footer.html")
	if err != nil {
		ErrorLogger.Printf("Erreur template home: %v", err)
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "home.html", userInfos); err != nil {
		ErrorLogger.Printf("Erreur rendu template home: %v", err)
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
	}
}

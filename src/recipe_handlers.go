package yboost

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"os"
)

func Recettes(w http.ResponseWriter, r *http.Request) {
	donnees, err := os.ReadFile("data/recettes.json")

	if err != nil {
		http.Error(w, "Erreur lors de la lecture des recettes", http.StatusInternalServerError)
		return
	}

	if !json.Valid(donnees) {
		http.Error(w, "Fichier de recettes invalide", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(donnees)
}

func createRecipeHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/home", http.StatusSeeOther)
		return
	}
	if !userInfos.IsConnected {
		http.Redirect(w, r, "/connexion", http.StatusSeeOther)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	ingredients := r.FormValue("ingredients")
	country := r.FormValue("country_of_origin")
	dishType := r.FormValue("dish_type")
	dietType := r.FormValue("diet_type")
	instructions := r.FormValue("instructions")
	photoURL := r.FormValue("photo_url")

	if title != "" && ingredients != "" && instructions != "" {
		err := CreateRecipe(int(userInfos.UserID), title, description, ingredients, country, dishType, dietType, instructions, photoURL)
		if err != nil {
			ErrorLogger.Printf("Erreur insertion recette: %v", err)
		}
	}
	http.Redirect(w, r, "/home", http.StatusSeeOther)
}

type PageData struct {
	User    *UserInfos
	Recipes []Recipe
}

func recipeHomeHandler(w http.ResponseWriter, r *http.Request, userInfos *UserInfos) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	recipes, err := GetAllRecipes()
	if err != nil {
		ErrorLogger.Printf("Erreur chargement recettes: %v", err)
		http.Error(w, "Erreur chargement des recettes", http.StatusInternalServerError)
		return
	}
	LoadFlash(w, r, userInfos)

	data := PageData{
		User:    userInfos,
		Recipes: recipes,
	}

	tmpl, err := template.ParseFiles("pages/home.html", "tmpl/header.html", "tmpl/footer.html")
	if err != nil {
		ErrorLogger.Printf("Erreur template home: %v", err)
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}

	var page bytes.Buffer
	if err := tmpl.ExecuteTemplate(&page, "home.html", data); err != nil {
		ErrorLogger.Printf("Erreur rendu template home: %v", err)
		http.Error(w, "Erreur chargement page", http.StatusInternalServerError)
		return
	}
	if _, err := w.Write(page.Bytes()); err != nil {
		ErrorLogger.Printf("Erreur envoi page home: %v", err)
	}
}

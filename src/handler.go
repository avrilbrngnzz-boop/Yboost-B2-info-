package yboost

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
)

func Home(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("frontend/home.html")

	if err != nil {
		log.Fatal(err)
	}

	tmpl.Execute(w, nil)
}

func Recettes(w http.ResponseWriter, r *http.Request) {
	donnees, err := os.ReadFile("data/recettes.json")

	if err != nil {
		http.Error(w, "Erreur lors de la lecture des recettes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(donnees)

	_ = json.Valid(donnees)
}

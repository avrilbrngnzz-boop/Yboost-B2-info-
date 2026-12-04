package yboost

import (
	"encoding/json"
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

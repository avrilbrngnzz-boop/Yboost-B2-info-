package main

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
	yboost "yboost/src"
)

func main() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("Impossible de charger le fichier .env: %v", err)
	}

	yboost.InitLogger()
	yboost.CreateDB() //a faire
	yboost.StartServer()
}
